package plugin

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"maps"
	"os"
	"os/exec"
	"slices"
	"sync"
	"time"
)

const messageLimit = 4 << 20

// Serve handles one bounded JSON request, streaming log records followed by one
// response. A request it cannot handle is answered with an error response and
// returned, so the host reads why; describe is answered whatever else its
// request carries. Handler errors retain partial output. Stdout belongs to the
// protocol.
func Serve(ctx context.Context, in io.Reader, out io.Writer, registry *Registry) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	stream := &responseStream{out: out}
	var request Request
	var data json.RawMessage
	err := decodeMessage(in, &data)
	if err == nil {
		// Only method belongs to the stable describe request. Other fields may
		// use types from an operation interface this SDK does not implement.
		var header struct {
			Method string `json:"method"`
		}
		err = json.Unmarshal(data, &header)
		request.Method = header.Method
		if err == nil && request.Method != "describe" {
			err = json.Unmarshal(data, &request)
		}
	}
	if err == nil {
		err = validateRequest(request)
	}
	if err != nil {
		err = fmt.Errorf("plugin request: %w", err)
		return errors.Join(err, stream.send(wireResponse{Error: err.Error()}))
	}
	ctx = WithLogger(ctx, slog.New(slog.NewJSONHandler(stream, &slog.HandlerOptions{Level: request.LogLevel})))
	response, err := registry.Handle(ctx, request)
	if err != nil {
		response.Error = err.Error()
	}
	return stream.send(wireResponse{Response: response})
}

// Run invokes an explicitly selected executable without a shell or a
// sandbox. Credentials belong in the operation request. Inheriting unrelated
// runner credentials would expose them even to a describe call.
// A complete response and successful process exit finish the operation even if
// descendants retain output descriptors. Cancellation ends the process. Partial
// output survives operation/process errors.
func Run(ctx context.Context, executable string, request Request) (Response, error) {
	if err := validateRequest(request); err != nil {
		return Response{}, err
	}
	request.LogLevel = slog.LevelError
	for _, level := range []slog.Level{slog.LevelDebug, slog.LevelInfo, slog.LevelWarn, slog.LevelError} {
		if Logger(ctx).Enabled(ctx, level) {
			request.LogLevel = level
			break
		}
	}
	data, err := json.Marshal(request)
	if err != nil {
		return Response{}, fmt.Errorf("plugin request: %w", err)
	}
	if len(data) > messageLimit {
		return Response{}, errors.New("plugin request exceeds size limit")
	}
	processCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	command := exec.CommandContext(processCtx, executable)
	command.Env = []string{}
	for _, key := range []string{
		"PATH", "PATHEXT", "SystemRoot", "TMPDIR", "TMP", "TEMP",
		"SSL_CERT_FILE", "SSL_CERT_DIR", "HTTP_PROXY", "HTTPS_PROXY", "NO_PROXY",
		"http_proxy", "https_proxy", "no_proxy",
	} {
		if value, ok := os.LookupEnv(key); ok {
			command.Env = append(command.Env, key+"="+value)
		}
	}
	command.Stdin = bytes.NewReader(data)
	command.WaitDelay = time.Second
	stdout := &responseReader{ctx: ctx, cancel: cancel}
	command.Stdout = stdout
	// A nil Stderr discards potentially sensitive diagnostics without a pipe.
	processErr := command.Run()
	if stdout.pending.Len() > 0 && stdout.err == nil {
		stdout.err = stdout.accept(stdout.pending.Bytes())
	}
	response := stdout.response
	if stdout.err != nil || !stdout.finished {
		if ctx.Err() != nil {
			return response, ctx.Err()
		}
		if stdout.err != nil {
			return response, fmt.Errorf("plugin response: %w", stdout.err)
		}
		if processErr != nil {
			return response, fmt.Errorf("plugin exited without a response: %w", processErr)
		}
		return response, errors.New("plugin exited without a response")
	}
	if ctx.Err() != nil {
		return response, ctx.Err()
	}
	if response.Error != "" {
		return response, fmt.Errorf("plugin: %s", response.Error)
	}
	// ErrWaitDelay only reports unclosed pipes after a successful process exit.
	// The complete response remains valid when descendants hold stdout open.
	if processErr != nil && !errors.Is(processErr, exec.ErrWaitDelay) {
		return response, fmt.Errorf("plugin process: %w", processErr)
	}
	return response, nil
}

// decode reads one bounded JSON object and rejects fields value does not have.
func decode(reader io.Reader, value any) error {
	return readObject(reader, value, true)
}

// decodeMessage reads one bounded protocol message. Messages ignore fields they
// do not have, so a host and a plugin built against different SDKs can still
// read each other's describe exchange.
func decodeMessage(reader io.Reader, value any) error {
	return readObject(reader, value, false)
}

func readObject(reader io.Reader, value any, strict bool) error {
	data, err := io.ReadAll(io.LimitReader(reader, messageLimit+1))
	if err != nil {
		return err
	}
	if len(data) > messageLimit {
		return errors.New("message exceeds size limit")
	}
	data = bytes.TrimSpace(data)
	if len(data) == 0 || data[0] != '{' {
		return errors.New("message must contain exactly one JSON object")
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	if strict {
		decoder.DisallowUnknownFields()
	}
	if err := decoder.Decode(value); err != nil {
		return err
	}
	var trailing any
	if err := decoder.Decode(&trailing); !errors.Is(err, io.EOF) {
		return errors.New("message must contain exactly one JSON object")
	}
	return nil
}

type wireResponse struct {
	Response

	Log json.RawMessage `json:"log,omitempty"`
}

// responseStream serializes logs from concurrent handlers with the final result.
type responseStream struct {
	mu  sync.Mutex
	out io.Writer
	err error
}

func (s *responseStream) send(response wireResponse) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.err != nil {
		return s.err
	}
	data, err := json.Marshal(response)
	if err == nil && len(data) > messageLimit {
		err = errors.New("plugin response exceeds size limit")
	}
	if err == nil {
		_, err = s.out.Write(append(data, '\n'))
		// Only an I/O failure prevents the final result; rejected logs do not.
		s.err = err
	}
	return err
}

func (s *responseStream) Write(data []byte) (int, error) {
	err := s.send(wireResponse{Log: data})
	if err != nil {
		return 0, err
	}
	return len(data), nil
}

type responseReader struct {
	ctx      context.Context
	cancel   context.CancelFunc
	pending  bytes.Buffer
	response Response
	finished bool
	err      error
}

func (r *responseReader) Write(data []byte) (int, error) {
	n := len(data)
	for len(data) > 0 && r.err == nil {
		line, rest, complete := bytes.Cut(data, []byte{'\n'})
		if r.pending.Len()+len(line) > messageLimit {
			r.err = errors.New("plugin response exceeds size limit")
			break
		}
		_, _ = r.pending.Write(line)
		if complete {
			r.err = r.accept(r.pending.Bytes())
			r.pending.Reset()
		}
		data = rest
	}
	if r.err != nil {
		r.cancel()
		return 0, r.err
	}
	return n, nil
}

func (r *responseReader) accept(data []byte) error {
	if r.finished {
		return errors.New("message received after final response")
	}
	var message wireResponse
	if err := decodeMessage(bytes.NewReader(data), &message); err != nil {
		return err
	}
	if len(message.Log) == 0 {
		r.response, r.finished = message.Response, true
		return nil
	}
	if len(message.Output) != 0 || message.Error != "" {
		return errors.New("log message contains a result")
	}
	var record struct {
		Time    time.Time  `json:"time"`
		Level   slog.Level `json:"level"`
		Message string     `json:"msg"`
	}
	if err := json.Unmarshal(message.Log, &record); err != nil {
		return fmt.Errorf("log record: %w", err)
	}
	if record.Time.IsZero() || record.Message == "" {
		return errors.New("log record requires time and message")
	}
	var fields map[string]any
	decoder := json.NewDecoder(bytes.NewReader(message.Log))
	decoder.UseNumber()
	if err := decoder.Decode(&fields); err != nil {
		return err
	}
	delete(fields, "time")
	delete(fields, "level")
	delete(fields, "msg")
	attrs := make([]slog.Attr, 0, len(fields))
	for _, key := range slices.Sorted(maps.Keys(fields)) {
		attrs = append(attrs, slog.Any(key, logValue(key, fields[key])))
	}
	Logger(r.ctx).LogAttrs(r.ctx, record.Level, record.Message, attrs...)
	return nil
}

// logValue restores the integer and duration types that JSON erases, so plugin
// records read like the host's own.
func logValue(key string, value any) any {
	number, ok := value.(json.Number)
	if !ok {
		return value
	}
	if n, err := number.Int64(); err == nil {
		if key == "elapsed" {
			// Stage durations are encoded as nanoseconds.
			return time.Duration(n)
		}
		return n
	}
	f, _ := number.Float64()
	return f
}
