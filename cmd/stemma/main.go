// Stemma is a finite, reproducible software artifact pipeline.
package main

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"os/signal"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/dustin/go-humanize"
	"github.com/spf13/cobra"
	"github.com/woodleighschool/stemma/internal/cas"
	"github.com/woodleighschool/stemma/internal/config"
	"github.com/woodleighschool/stemma/internal/engine"
	"github.com/woodleighschool/stemma/internal/fileio"
	"github.com/woodleighschool/stemma/internal/icon"
	"github.com/woodleighschool/stemma/internal/intunewin"
	"github.com/woodleighschool/stemma/internal/lock"
	"github.com/woodleighschool/stemma/internal/mcpserver"
	"github.com/woodleighschool/stemma/internal/pkgbuild"
	pluginstore "github.com/woodleighschool/stemma/internal/plugins"
	"github.com/woodleighschool/stemma/internal/reconcile"
	"github.com/woodleighschool/stemma/plugin"
)

var version = "dev"
var commit = "unknown"
var date = "unknown"

var errInterrupted = errors.New("interrupted")

func main() {
	ctx, cancel, interrupt := interruptContext()
	cmd, finish := command(os.Stdout, os.Stderr, interrupt)
	err := cmd.ExecuteContext(ctx)
	if errors.Is(context.Cause(ctx), errInterrupted) {
		err = errInterrupted
	}
	err = finish(err)
	cancel()
	os.Exit(exitCode(err))
}

func exitCode(err error) int {
	switch {
	case err == nil:
		return 0
	case errors.Is(err, errInterrupted):
		return 130
	case err == reconcile.ErrProposalsFailed: //nolint:errorlint // A joined I/O failure is a general failure.
		return 2
	default:
		return 1
	}
}

func interruptContext() (context.Context, context.CancelFunc, context.CancelFunc) {
	ctx, cancel := context.WithCancelCause(context.Background())
	signals := make(chan os.Signal, 1)
	signal.Notify(signals, os.Interrupt, syscall.SIGTERM)
	go func() {
		select {
		case <-signals:
			// Restore the OS action before publishing cancellation: a second
			// interrupt can exit even if cleanup or a native call is blocked.
			signal.Stop(signals)
			cancel(errInterrupted)
		case <-ctx.Done():
			signal.Stop(signals)
		}
	}()
	return ctx, func() { cancel(context.Canceled) }, func() { cancel(errInterrupted) }
}

// GH_TOKEN takes precedence as it does in the GitHub CLI.
func githubToken() string { return cmp.Or(os.Getenv("GH_TOKEN"), os.Getenv("GITHUB_TOKEN")) }

// cli is what every command shares: the project and cache flags, the GitHub
// token, and the output that renders progress and reports.
type cli struct {
	out                           io.Writer
	display                       *commandOutput
	rootDir, configPath, cacheDir string
	cacheSize                     string
	jobs                          int
	cachePolicy                   cas.Policy
	githubToken                   string
	result                        func() error
}

func command(out, errOut io.Writer, interrupt func()) (*cobra.Command, func(error) error) {
	display := newCommandOutput(out, errOut)
	display.interrupt = interrupt
	c := &cli{out: finalWriter{Writer: out, output: display}, display: display, githubToken: githubToken()}
	root := &cobra.Command{Use: "stemma", Short: "Resolve, prepare and publish reviewed software artifacts", SilenceErrors: true, SilenceUsage: true, Version: version}
	root.PersistentPreRunE = func(cmd *cobra.Command, _ []string) error {
		if !cmd.Flags().Changed("jobs") {
			if value := os.Getenv("STEMMA_JOBS"); value != "" {
				n, err := strconv.Atoi(value)
				if err != nil {
					return errors.New("STEMMA_JOBS must be an integer")
				}
				c.jobs = n
			}
		}
		if !cmd.Flags().Changed("cache-dir") {
			c.cacheDir = os.Getenv("STEMMA_CACHE_DIR")
		}
		if !cmd.Flags().Changed("cache-max-size") {
			c.cacheSize = cmp.Or(os.Getenv("STEMMA_CACHE_MAX_SIZE"), c.cacheSize)
		}
		if c.jobs < 1 {
			return errors.New("jobs must be at least 1")
		}
		policy, err := parseCachePolicy(c.cacheSize)
		if err != nil {
			return err
		}
		c.cachePolicy = policy
		return display.start(cmd)
	}
	root.SetVersionTemplate("{{.Name}} {{.Version}}\n")
	root.PersistentFlags().IntVar(&c.jobs, "jobs", 2, "Maximum resources to acquire and prepare concurrently")
	root.PersistentFlags().Bool("no-progress", false, "Disable progress display")
	root.SetOut(c.out)
	root.SetErr(errOut)
	root.PersistentFlags().StringVar(&c.rootDir, "root", "", "Stemma project directory (discovered from the current directory)")
	root.PersistentFlags().StringVar(&c.configPath, "config", "", "Path to stemma.yaml")
	root.PersistentFlags().StringVar(&c.cacheDir, "cache-dir", "", "Disposable content cache directory")
	root.PersistentFlags().StringVar(&c.cacheSize, "cache-max-size", "32GiB", "Soft retained-cache budget; 0 disables automatic content eviction")
	root.AddCommand(c.versionCommand(), c.schemaCommand(), c.validateCommand(), c.mcpCommand())
	for _, method := range []string{"update", "prepare", "signature", "icon", "plan", "apply"} {
		root.AddCommand(c.runCommand(method))
	}
	root.AddCommand(c.artifactCommand(), c.reconcileCommand(), c.inspectCommand(), packageCommand(c.out), c.cacheCommand(), c.pluginsCommand())
	c.maintainCommands(root)
	return root, display.finish
}

func (c *cli) project() (string, error) { return findConfig(c.rootDir, c.configPath) }

func (c *cli) versionCommand() *cobra.Command {
	cmd := &cobra.Command{Use: "version", Short: "Print build information", Args: cobra.NoArgs}
	asJSON := jsonFlag(cmd)
	cmd.RunE = func(_ *cobra.Command, _ []string) error {
		if *asJSON {
			return writeJSON(c.out, map[string]string{"version": version, "commit": commit, "date": date})
		}
		_, err := fmt.Fprintf(c.out, "stemma %s (commit %s, built %s)\n", version, commit, date)
		return err
	}
	return cmd
}

func (c *cli) schemaCommand() *cobra.Command {
	var output string
	var offline, builtins bool
	cmd := &cobra.Command{Use: "schema --output-file PATH", Short: "Write the catalog JSON Schema for the loaded plugin registry", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
		if output == "" {
			return errors.New("output path is required; use --output-file - for stdout")
		}
		var data []byte
		var err error
		if builtins {
			data, err = engine.BuiltinSchema()
		} else {
			path, resolveErr := c.project()
			if resolveErr != nil {
				return resolveErr
			}
			data, err = engine.Schema(cmd.Context(), engine.Options{ConfigPath: path, CacheDir: c.cacheDir, Lock: lock.Options{Offline: offline}})
		}
		if err != nil {
			return err
		}
		if output == "-" {
			_, err = c.out.Write(data)
			return err
		}
		if err := fileio.Write(output, data, 0o644); err != nil {
			return err
		}
		return printResult(c.out, output, "written")
	}}
	cmd.Flags().StringVar(&output, "output-file", "", "Required output path; - writes to stdout")
	_ = cmd.MarkFlagRequired("output-file")
	cmd.Flags().BoolVar(&builtins, "builtins", false, "Describe built-in operations without loading a project")
	cmd.Flags().BoolVar(&offline, "offline", false, "Use cached plugins without contacting a registry")
	cmd.MarkFlagsMutuallyExclusive("builtins", "offline")
	return cmd
}

func (c *cli) validateCommand() *cobra.Command {
	var offline, locked bool
	cmd := &cobra.Command{Use: "validate", Short: "Check catalog declarations without environment values or software acquisition", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
		path, err := c.project()
		if err != nil {
			return err
		}
		if err := engine.ValidateProject(cmd.Context(), engine.Options{ConfigPath: path, CacheDir: c.cacheDir, Jobs: c.jobs, CheckLock: locked, Lock: lock.Options{Offline: offline}}); err != nil {
			return err
		}
		return printResult(c.out, filepath.Base(path), "valid")
	}}
	cmd.Flags().BoolVar(&locked, "locked", false, "Check that lock entries cover the default run and name declared resources")
	cmd.Flags().BoolVar(&offline, "offline", false, "Use cached plugins without contacting a registry")
	return cmd
}

func (c *cli) mcpCommand() *cobra.Command {
	return &cobra.Command{Use: "mcp", Short: "Serve this project's tools to agents over MCP on standard input and output", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
		path, err := c.project()
		if err != nil {
			return err
		}
		return mcpserver.Run(cmd.Context(), mcpserver.Options{ConfigPath: path, CacheDir: c.cacheDir, CachePolicy: c.cachePolicy, Jobs: c.jobs, GitHubToken: c.githubToken, Version: version})
	}}
}

var runShort = map[string]string{
	"update":    "Resolve current sources and update their lock documents",
	"prepare":   "Prepare resources from the lock without publication",
	"signature": "Derive signed or unsigned expectations for each signing subject",
	"icon":      "Create declared icon assets from the artwork prepared software carries",
	"plan":      "Observe destinations and report changes without writing them",
	"apply":     "Re-observe and reconcile destinations once",
}

func (c *cli) runCommand(method string) *cobra.Command {
	var offline bool
	var icons engine.IconOptions
	var input engine.InputSelection
	var presentation, changedSince string
	var profiles []string
	cmd := &cobra.Command{Use: method + " [Kind/name...]", Short: runShort[method]}
	jsonFlag(cmd)
	switch method {
	case "update":
		cmd.Flags().BoolP("verbose", "v", false, "Show unchanged resources and changed lock fields")
	case "plan", "apply":
		cmd.Flags().BoolP("verbose", "v", false, "Show unchanged resources, derived fields, rebuilds and upload details")
	}
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		path, err := c.project()
		if err != nil {
			return err
		}
		if method == "icon" {
			if icons.Presentation, err = icon.ParsePresentation(presentation); err != nil {
				return err
			}
		}
		c.display.explicit = len(args) != 0
		report, runErr := engine.Run(cmd.Context(), engine.Options{ConfigPath: path, CacheDir: c.cacheDir, Jobs: c.jobs, GitHubToken: c.githubToken, Method: method, Resources: args, Profiles: profiles, ChangedSince: changedSince, Icons: icons, Input: input, Started: c.display.started, ResourceDone: func(resource engine.ResourceReport) error {
			return c.display.resourceDone(method, resource)
		}, Lock: lock.Options{Offline: offline}})
		c.result = func() error {
			if err := c.display.report(c.out, method, report); err != nil {
				return fmt.Errorf("write report: %w", err)
			}
			return nil
		}
		return runErr
	}
	cmd.Flags().BoolVar(&offline, "offline", false, "Use cached locked inputs without source network access")
	cmd.Flags().StringArrayVar(&profiles, "profile", nil, "Run the resources that declare the profile `NAME` instead of those that declare none; repeat for more")
	if method == "prepare" {
		cmd.Flags().StringVar(&changedSince, "changed-since", "", "Check the lock, then prepare only resources whose preparation changed since the Git revision `REV`")
	}
	if method == "icon" {
		cmd.Flags().StringVar(&input.Name, "input", "", "Extract from one resource's locked input without building its output")
		cmd.Flags().StringVar(&icons.From, "from", "", "Extract from the local application, installer or artwork file at `PATH` instead of the resource's software")
		cmd.Flags().StringVar(&input.Path, "path", "", "Application or artwork path within the resource's installer, the selected input or the local source")
		cmd.MarkFlagsMutuallyExclusive("input", "from")
		cmd.Flags().BoolVar(&icons.Force, "force", false, "Replace icon assets that already exist")
		cmd.Flags().StringVar(&presentation, "presentation", string(icon.Auto), "Icon presentation: auto (glassy on macOS, raw elsewhere), raw or glassy")
		cmd.Flags().IntVar(&icons.Size, "size", icon.Size, "Glassy icon width and height in pixels")
	}
	return cmd
}

const readUsage = "Print one file inside it instead, or the names a directory holds; inside a package, an entry or a file below Scripts or Payload"

// readOutput preserves file bytes in pipes and guards terminal output.
func (c *cli) readOutput() io.Writer {
	if isTerminal(c.out) {
		return memberOutput{c.out}
	}
	return c.out
}

// memberOutput keeps NUL and escape bytes off the terminal.
type memberOutput struct{ io.Writer }

func (w memberOutput) Write(p []byte) (int, error) {
	if bytes.ContainsAny(p, "\x00\x1b") {
		return 0, errors.New("the file contains NUL or terminal escape bytes; redirect the output to save it")
	}
	return w.Writer.Write(p)
}

func (c *cli) artifactCommand() *cobra.Command {
	var output, outputFile, read string
	var offline, noInputLock bool
	cmd := &cobra.Command{Use: "artifact Kind/name", Short: "Prepare one resource from the lock and print the path of its artifact", Args: cobra.ExactArgs(1), RunE: func(cmd *cobra.Command, args []string) error {
		path, err := c.project()
		if err != nil {
			return err
		}
		report, err := engine.Run(cmd.Context(), engine.Options{ConfigPath: path, CacheDir: c.cacheDir, GitHubToken: c.githubToken, Method: "artifact", Resources: args, Output: output, OutputFile: outputFile, Read: read, ReadTo: c.readOutput(), ResourceDone: func(resource engine.ResourceReport) error {
			return c.display.resourceDone("artifact", resource)
		}, Lock: lock.Options{Offline: offline, IgnoreInputs: noInputLock}})
		if err != nil || read != "" {
			return err
		}
		_, err = fmt.Fprintln(c.out, report.Artifact)
		return err
	}}
	cmd.Flags().StringVar(&output, "output", "installer", "Resource output to materialize")
	cmd.Flags().StringVar(&outputFile, "output-file", "", "Export to a new file or directory outside the disposable cache")
	cmd.Flags().StringVar(&read, "read", "", readUsage)
	cmd.MarkFlagsMutuallyExclusive("read", "output-file")
	cmd.Flags().BoolVar(&offline, "offline", false, "Use cached locked inputs without source network access")
	cmd.Flags().BoolVar(&noInputLock, "no-input-lock", false, "Resolve inputs from their sources now instead of their lock entries; plugins stay locked")
	cmd.MarkFlagsMutuallyExclusive("offline", "no-input-lock")
	return cmd
}

func (c *cli) reconcileCommand() *cobra.Command {
	var stateDir string
	var reapply bool
	cmd := &cobra.Command{Use: "reconcile", Short: "Apply the reviewed branch of this checkout and propose lock updates as pull requests", Args: cobra.NoArgs}
	jsonFlag(cmd)
	cmd.Flags().BoolP("verbose", "v", false, "Show unchanged resources and proposals, derived fields, rebuilds and upload details")
	cmd.Flags().BoolVar(&reapply, "reapply", false, "Apply the reviewed commit again after a settings change or destination drift")
	cmd.Flags().StringVar(&stateDir, "state-dir", "", "Directory recording the last reviewed commit applied in full")
	cmd.RunE = func(cmd *cobra.Command, _ []string) error {
		path, err := c.project()
		if err != nil {
			return err
		}
		if !cmd.Flags().Changed("state-dir") {
			stateDir = os.Getenv("STEMMA_STATE_DIR")
		}
		report, runErr := reconcile.Run(cmd.Context(), reconcile.Options{ConfigPath: path, CacheDir: c.cacheDir, StateDir: stateDir, Reapply: reapply, Jobs: c.jobs, GitHubToken: c.githubToken, Started: c.display.started, ResourceDone: c.display.resourceDone, ApplyDone: c.display.applyDone, ProposalDone: c.display.proposalDone})
		c.result = func() error {
			if err := c.display.reconciled(c.out, report); err != nil {
				return fmt.Errorf("write report: %w", err)
			}
			return nil
		}
		return runErr
	}
	return cmd
}

func (c *cli) inspectCommand() *cobra.Command {
	var input, selection, read string
	var offline, noInputLock bool
	cmd := &cobra.Command{Use: "inspect PATH | Kind/name --input NAME", Short: "Describe a local artifact or resource input without executing it", Args: cobra.ExactArgs(1)}
	cmd.Flags().StringVar(&input, "input", "", "Inspect this resource input without building the resource")
	cmd.Flags().StringVar(&selection, "path", "", "Subject path within the artifact or resource input")
	cmd.Flags().StringVar(&read, "read", "", readUsage)
	cmd.Flags().BoolVar(&offline, "offline", false, "Use cached locked inputs without source network access")
	cmd.Flags().BoolVar(&noInputLock, "no-input-lock", false, "Resolve current inputs without changing their lock entries")
	cmd.MarkFlagsMutuallyExclusive("offline", "no-input-lock")
	asJSON := jsonFlag(cmd)
	cmd.MarkFlagsMutuallyExclusive("read", "path")
	cmd.MarkFlagsMutuallyExclusive("read", "json")
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		if input != "" {
			path, err := c.project()
			if err != nil {
				return err
			}
			report, err := engine.Run(cmd.Context(), engine.Options{ConfigPath: path, CacheDir: c.cacheDir, GitHubToken: c.githubToken, Method: "inspect", Resources: args, Input: engine.InputSelection{Name: input, Path: selection}, Read: read, ReadTo: c.readOutput(), Lock: lock.Options{Offline: offline, IgnoreInputs: noInputLock}})
			if err != nil || read != "" {
				return err
			}
			if *asJSON {
				return writeJSON(c.out, report.Inspection)
			}
			_, err = io.WriteString(c.out, renderInspection(newTextStyle(c.out), *report.Inspection))
			return err
		}
		if offline || noInputLock {
			return errors.New("input options require --input NAME")
		}
		if read != "" {
			return engine.ReadMember(cmd.Context(), args[0], read, c.readOutput())
		}
		if strings.EqualFold(filepath.Ext(args[0]), ".intunewin") {
			if selection != "" {
				return errors.New("intunewin inspection does not accept --path")
			}
			done := plugin.Stage(cmd.Context(), "Inspecting artifact", plugin.Detail(filepath.Base(args[0])))
			envelope, err := intunewin.Inspect(cmd.Context(), args[0])
			done(err)
			if err != nil {
				return err
			}
			if *asJSON {
				return writeJSON(c.out, envelope)
			}
			_, err = io.WriteString(c.out, renderEnvelope(newTextStyle(c.out), filepath.Base(args[0]), envelope))
			return err
		}
		inspection, err := engine.Inspect(cmd.Context(), args[0], selection)
		if err != nil {
			return err
		}
		if *asJSON {
			return writeJSON(c.out, inspection)
		}
		_, err = io.WriteString(c.out, renderInspection(newTextStyle(c.out), inspection))
		return err
	}
	return cmd
}

func (c *cli) pluginsCommand() *cobra.Command {
	cmd := &cobra.Command{Use: "plugins", Short: "Inspect, update and publish executable plugins"}
	var offline bool
	list := &cobra.Command{Use: "list", Short: "List declared plugins and their recorded pins without executing them", Args: cobra.NoArgs}
	listJSON := jsonFlag(list)

	list.RunE = func(cmd *cobra.Command, _ []string) error {
		path, err := c.project()
		if err != nil {
			return err
		}
		reports, listErr := engine.ListPlugins(cmd.Context(), path)
		if listErr != nil {
			return listErr
		}
		if *listJSON {
			err = writeJSON(c.out, reports)
		} else {
			err = printPlugins(c.out, reports)
		}
		if err != nil {
			return fmt.Errorf("write report: %w", err)
		}
		return nil
	}
	var verify bool
	inspect := &cobra.Command{Use: "inspect", Short: "Load locked plugins and inspect their live capabilities", Args: cobra.NoArgs}
	inspectJSON := jsonFlag(inspect)
	inspect.Flags().BoolVar(&offline, "offline", false, "Use cached plugins without contacting a registry")
	inspect.Flags().BoolVar(&verify, "verify", false, "Compare installed plugin files with the pinned code")
	inspect.RunE = func(cmd *cobra.Command, _ []string) error {
		path, err := c.project()
		if err != nil {
			return err
		}
		reports, inspectErr := engine.InspectPlugins(cmd.Context(), engine.Options{ConfigPath: path, CacheDir: c.cacheDir, Lock: lock.Options{Offline: offline}}, verify)
		if cmd.Context().Err() != nil {
			return cmd.Context().Err()
		}
		if inspectErr != nil && !errors.Is(inspectErr, engine.ErrPluginsFailed) {
			return inspectErr
		}
		if *inspectJSON {
			err = writeJSON(c.out, reports)
		} else {
			err = printPlugins(c.out, reports)
		}
		return errors.Join(inspectErr, err)
	}
	update := &cobra.Command{Use: "update [NAME...]", Short: "Lock plugins to the code their declarations select now", Args: cobra.ArbitraryArgs}
	updateJSON := jsonFlag(update)
	update.RunE = func(cmd *cobra.Command, args []string) error {
		path, err := c.project()
		if err != nil {
			return err
		}
		result, updateErr := engine.UpdatePlugins(cmd.Context(), engine.Options{ConfigPath: path, CacheDir: c.cacheDir}, args)
		if updateErr != nil && !errors.Is(updateErr, engine.ErrPluginsFailed) {
			return updateErr
		}
		if *updateJSON {
			err = writeJSON(c.out, result)
		} else {
			_, err = io.WriteString(c.out, pluginUpdate(newTextStyle(c.out), result))
		}
		if err != nil {
			return errors.Join(updateErr, fmt.Errorf("write report: %w", err))
		}
		return updateErr
	}
	cmd.AddCommand(list, inspect, update, publishCommand(c.out))
	return cmd
}

func publishCommand(out io.Writer) *cobra.Command {
	var dist, archiveID string
	var annotations []string
	cmd := &cobra.Command{Use: "publish IMAGE --goreleaser DIST", Short: "Publish GoReleaser plugin bundles as an OCI platform index", Args: cobra.ExactArgs(1)}
	publishJSON := jsonFlag(cmd)
	cmd.Flags().StringVar(&dist, "goreleaser", "", "GoReleaser dist directory whose artifacts.json lists the bundles; run in the directory GoReleaser ran in")
	cmd.Flags().StringVar(&archiveID, "goreleaser-id", "", "GoReleaser archive id of the bundles, when more than one archive id builds tar.zst")
	cmd.Flags().StringArrayVar(&annotations, "annotation", nil, "Manifest and index annotation as KEY=VALUE, beside the version and revision GoReleaser recorded; repeat for more")
	_ = cmd.MarkFlagRequired("goreleaser")
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		values := map[string]string{}
		for _, annotation := range annotations {
			key, value, ok := strings.Cut(annotation, "=")
			if !ok || key == "" {
				return fmt.Errorf("annotation %q must be KEY=VALUE", annotation)
			}
			values[key] = value
		}
		done := plugin.Stage(cmd.Context(), "Publishing plugin", plugin.Detail(args[0]))
		bundles, err := pluginstore.GoReleaserBundles(dist, archiveID)
		var labels map[string]string
		if err == nil {
			labels, err = pluginstore.GoReleaserAnnotations(dist)
		}
		var digest string
		if err == nil {
			maps.Copy(labels, values)
			digest, err = pluginstore.Publish(cmd.Context(), args[0], bundles, labels)
		}
		done(err)
		if err != nil {
			return err
		}
		published := publishedPlugin{Image: args[0], Digest: digest}
		for _, bundle := range bundles {
			published.Platforms = append(published.Platforms, bundle.Platform.OS+"/"+bundle.Platform.Architecture)
		}
		slices.Sort(published.Platforms)
		if *publishJSON {
			return writeJSON(out, published)
		}
		return printResult(out, published.Image, "published", [2]string{"digest", published.Digest}, [2]string{"platforms", strings.Join(published.Platforms, ", ")})
	}
	return cmd
}

func packageCommand(out io.Writer) *cobra.Command {
	cmd := &cobra.Command{Use: "package", Short: "Build destination transport containers"}
	envelope := &cobra.Command{Use: "intunewin SOURCE_DIRECTORY SETUP_FILE OUTPUT", Short: "Build a randomized Intune Windows envelope", Args: cobra.ExactArgs(3)}
	envelopeJSON := jsonFlag(envelope)
	envelope.RunE = func(cmd *cobra.Command, args []string) error {
		result, err := intunewin.Write(cmd.Context(), args[0], args[1], args[2])
		if err != nil {
			return err
		}
		if *envelopeJSON {
			return writeJSON(out, struct {
				intunewin.Metadata

				Output string `json:"output"`
			}{Output: args[2], Metadata: result})
		}
		return printResult(out, args[2], "packaged", [2]string{"setup file", result.SetupFile}, [2]string{"encrypted size", humanize.IBytes(uint64(max(0, result.EncryptedContentSize)))})
	}
	cmd.AddCommand(envelope)
	var options pkgbuild.Options
	pkg := &cobra.Command{Use: "pkg SOURCE_DIRECTORY OUTPUT", Short: "Build a portable payload or scripts-only Apple package", Long: "Build a portable Apple package, preserving source modification times.\nSet SOURCE_DATE_EPOCH to normalize timestamps for reproducible standalone builds.", Args: cobra.ExactArgs(2), RunE: func(cmd *cobra.Command, args []string) error {
		if value, ok := os.LookupEnv("SOURCE_DATE_EPOCH"); ok {
			seconds, err := strconv.ParseUint(value, 10, 32)
			if err != nil {
				return errors.New("SOURCE_DATE_EPOCH must be an integer from 0 to 4294967295")
			}
			options.Timestamp = time.Unix(int64(seconds), 0).UTC()
		}
		if err := pkgbuild.Build(cmd.Context(), args[0], args[1], options); err != nil {
			return err
		}
		return printResult(out, args[1], "packaged")
	}}
	pkg.Flags().StringVar(&options.Identifier, "identifier", "", "Package receipt identifier")
	pkg.Flags().StringVar(&options.Version, "version", "", "Package receipt version")
	pkg.Flags().StringVar(&options.Payload, "payload", "", "Payload directory relative to the source; omit for scripts-only")
	pkg.Flags().StringVar((*string)(&options.Compression), "compression", string(pkgbuild.Gzip), "Payload compression: gzip or xz")
	pkg.Flags().StringVar(&options.InstallLocation, "install-location", "/", "Absolute target installation location")
	pkg.Flags().StringVar(&options.Scripts, "scripts", "", "Directory of installer hooks and resources relative to the source")
	cmd.AddCommand(pkg)
	return cmd
}

func findConfig(root, path string) (string, error) {
	if path != "" {
		return filepath.Abs(path)
	}
	if root != "" {
		return filepath.Abs(filepath.Join(root, "stemma.yaml"))
	}
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	project, err := config.FindRoot(dir)
	if err != nil {
		return "", err
	}
	return filepath.Join(project, "stemma.yaml"), nil
}

func jsonFlag(cmd *cobra.Command) *bool {
	return cmd.Flags().Bool("json", false, "Print the report as JSON")
}

func writeJSON(out io.Writer, value any) error {
	encoder := json.NewEncoder(out)
	encoder.SetIndent("", "  ")
	return encoder.Encode(value)
}
