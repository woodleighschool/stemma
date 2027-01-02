# Changelog

## [0.13.1](https://github.com/woodleighschool/stemma/compare/v0.13.0...v0.13.1) (2027-01-01)


### Bug Fixes

* **cli:** highlight fields and keep piped values intact ([9e21ebf](https://github.com/woodleighschool/stemma/commit/9e21ebf0794cb28a35c781c0c26ebed7ccbbec53))
* **engine:** read environment values only in the steps that use them ([0a39a63](https://github.com/woodleighschool/stemma/commit/0a39a63f36486ab57a81196192703c1e804d64a0))
* **go:** update module charm.land/bubbletea/v2 (v2.4.1 → v2.4.2) ([#438](https://github.com/woodleighschool/stemma/issues/438)) ([ec41d71](https://github.com/woodleighschool/stemma/commit/ec41d7190fa32133af9d1bb1d5552114f71ed3d4))
* **go:** update module github.com/bmatcuk/doublestar/v4 (v4.10.7 → v4.10.9) ([#431](https://github.com/woodleighschool/stemma/issues/431)) ([d65327c](https://github.com/woodleighschool/stemma/commit/d65327c4310d37b810ceb33ebc4f7605c0c7036a))
* **go:** update module github.com/ncruces/go-sqlite3 (v0.39.0 → v0.39.1) ([#433](https://github.com/woodleighschool/stemma/issues/433)) ([8e04ef4](https://github.com/woodleighschool/stemma/commit/8e04ef4ef83c564bc737f0874590513887f4b1b4))

## [0.13.0](https://github.com/woodleighschool/stemma/compare/v0.12.4...v0.13.0) (2026-12-27)


### ⚠ BREAKING CHANGES

* report reviewed inputs and destination changes as resources finish
* **validate:** check configuration only

### Features

* add the catalog skill and link the starter template ([c66ca9d](https://github.com/woodleighschool/stemma/commit/c66ca9da3d440bb350363e8ddb8fe114f8fcb43a))
* **cache:** check stored content once and on request ([5d75641](https://github.com/woodleighschool/stemma/commit/5d7564158ebfd31e4eb33e3ae123e225b4649b5d))
* **cli:** show catalog progress and condense repeated version changes ([902e20d](https://github.com/woodleighschool/stemma/commit/902e20d1538c889cb979f38a251ca43200686f63))
* **engine:** schedule independent resources and protect pending dependencies ([a7e669e](https://github.com/woodleighschool/stemma/commit/a7e669e69d4b156fea7ea804dc5778c05db4565a))
* **plugin:** isolate process inputs and expose publication pins ([31ef40b](https://github.com/woodleighschool/stemma/commit/31ef40b43ed7a860d9134d68cea75f75df09c267))
* **progress:** report archive and inspection work ([7a6a046](https://github.com/woodleighschool/stemma/commit/7a6a046f6b885cbd1bd43bdf4e38d1660d015eda))
* **reconcile:** separate publication failures from proposal retries ([f9156f2](https://github.com/woodleighschool/stemma/commit/f9156f249f5afa50ab6aee589c55e9291af02907))
* report reviewed inputs and destination changes as resources finish ([b6049ad](https://github.com/woodleighschool/stemma/commit/b6049ad68310168392cdaed18f2a00056986a0f2))
* **report:** explain publication changes and package pruning ([a671223](https://github.com/woodleighschool/stemma/commit/a671223d08b719c0efdc2ecbff7d0c7c250e2257))
* **validate:** check configuration only ([fa18987](https://github.com/woodleighschool/stemma/commit/fa18987fdad21c711098ec7b76f993c4cfdd4ffe))
* **woodstar:** publish Munki content and protect referenced versions ([bea9466](https://github.com/woodleighschool/stemma/commit/bea9466e77a61662f91a90052ea9a1212c6c324d))


### Bug Fixes

* **apple:** verify file-backed bundle signatures ([ae22c78](https://github.com/woodleighschool/stemma/commit/ae22c7882fb328caf0284b8e404dce7caa34a3fa))
* **ci:** track the root mise config and lockfile ([8d060c3](https://github.com/woodleighschool/stemma/commit/8d060c32e710c9d177d57b1f306ade9dd1b2b4fd))
* **cli:** distinguish metadata refreshes from upgrades ([8d3352f](https://github.com/woodleighschool/stemma/commit/8d3352fa76fbdf1d7ea556431ee6da889328e3a9))
* **cli:** lead with the actionable diagnostic ([341d76c](https://github.com/woodleighschool/stemma/commit/341d76c0324345d5fbf5e96a59c763371e6c5099))
* **deps:** sync the module graph for upstream Relic ([a9987d0](https://github.com/woodleighschool/stemma/commit/a9987d06279acbdaecfc7bc8b37b5b1ff4c85ada))
* **engine:** reconcile ready destinations during preparation ([e9c71bf](https://github.com/woodleighschool/stemma/commit/e9c71bfa35d082480ea52b78affdd6f77842d029))
* **go:** update azure-sdk-for-go monorepo ([#365](https://github.com/woodleighschool/stemma/issues/365)) ([08da688](https://github.com/woodleighschool/stemma/commit/08da688c778feca0a2a70e31191c65a34805ad49))
* **go:** update module cel.dev/cel-go (v0.33.2 → v0.33.4) ([#326](https://github.com/woodleighschool/stemma/issues/326)) ([49b37d2](https://github.com/woodleighschool/stemma/commit/49b37d29c2d0d532d276bac29b7847cd7db45382))
* **go:** update module cel.dev/cel-go (v0.33.4 → v0.33.5) ([#410](https://github.com/woodleighschool/stemma/issues/410)) ([20e1c9f](https://github.com/woodleighschool/stemma/commit/20e1c9f41a7ad2fceeaaad76d4e4b887ce177de0))
* **go:** update module github.com/bmatcuk/doublestar/v4 (v4.10.4 → v4.10.7) ([#339](https://github.com/woodleighschool/stemma/issues/339)) ([fddb31e](https://github.com/woodleighschool/stemma/commit/fddb31e009f6d0909dde1ea8ad2b69a091ce8674))
* **go:** update module github.com/charmbracelet/bubbletea (v1.3.10 → v1.3.11) ([#359](https://github.com/woodleighschool/stemma/issues/359)) ([e3e10d1](https://github.com/woodleighschool/stemma/commit/e3e10d14aa0476badeb03026ebd4094fd7632110))
* **go:** update module github.com/charmbracelet/bubbletea (v1.3.11 → v2.4.1) ([#324](https://github.com/woodleighschool/stemma/issues/324)) ([c27d09c](https://github.com/woodleighschool/stemma/commit/c27d09cf6c9146d857d9bb2cb4e0a3e54d1f60ee))
* **go:** update module github.com/deploymenttheory/go-sdk-jamfpro-v2 (v0.17.0 → v0.18.0) ([#337](https://github.com/woodleighschool/stemma/issues/337)) ([51a1bdf](https://github.com/woodleighschool/stemma/commit/51a1bdf535e46c2bb91f00c8dd180d5f61dd1596))
* **go:** update module github.com/deploymenttheory/go-sdk-jamfpro-v2 (v0.18.0 → v0.19.0) ([#418](https://github.com/woodleighschool/stemma/issues/418)) ([cba901c](https://github.com/woodleighschool/stemma/commit/cba901c1809d8f1abf107d809de3b2d20f762832))
* **go:** update module github.com/go-git/go-git/v6 (v6.0.0-beta.1 → v6.0.0-beta.2) ([#366](https://github.com/woodleighschool/stemma/issues/366)) ([b195fde](https://github.com/woodleighschool/stemma/commit/b195fde89091a70d28519fcb27fc817b0a4009e1))
* **go:** update module github.com/golang-jwt/jwt/v5 (v5.3.1 → v5.4.0) ([#364](https://github.com/woodleighschool/stemma/issues/364)) ([184609a](https://github.com/woodleighschool/stemma/commit/184609a115038976fa3f128c22f62afc89f53cc1))
* **go:** update module github.com/google/go-github/v93 (v93.0.0 → v94.0.0) ([#426](https://github.com/woodleighschool/stemma/issues/426)) ([4d81af2](https://github.com/woodleighschool/stemma/commit/4d81af2c922fb1e53f7e7e1d618fa2024b965189))
* **go:** update module github.com/hydazz/relic/v8 (eefb65e → 02c54d5) ([#356](https://github.com/woodleighschool/stemma/issues/356)) ([7ea82a1](https://github.com/woodleighschool/stemma/commit/7ea82a18f108aa1dafd7171c77b6fd821685e035))
* **go:** update module github.com/kaptinlin/jsonschema (v0.9.10 → v0.9.11) ([#371](https://github.com/woodleighschool/stemma/issues/371)) ([8a4eb64](https://github.com/woodleighschool/stemma/commit/8a4eb64b7c0f71b703aa258e61522f0d722577da))
* **go:** update module github.com/kaptinlin/jsonschema (v0.9.11 → v0.9.12) ([#375](https://github.com/woodleighschool/stemma/issues/375)) ([dc0dae2](https://github.com/woodleighschool/stemma/commit/dc0dae21abd700d0985e5a99338582c7d7d113ef))
* **go:** update module github.com/kaptinlin/jsonschema (v0.9.12 → v0.9.14) ([#399](https://github.com/woodleighschool/stemma/issues/399)) ([dc74922](https://github.com/woodleighschool/stemma/commit/dc749228fa1c2909e298f533167ca2fe009ad04f))
* **go:** update module github.com/kaptinlin/jsonschema (v0.9.14 → v0.9.15) ([#424](https://github.com/woodleighschool/stemma/issues/424)) ([0c1c875](https://github.com/woodleighschool/stemma/commit/0c1c875255341ba02a8d913085b68c6a7785dfde))
* **go:** update module github.com/klauspost/compress (v1.20.4 → v1.20.5) ([#335](https://github.com/woodleighschool/stemma/issues/335)) ([536f390](https://github.com/woodleighschool/stemma/commit/536f39049713f2b59cdd1fa9f76a3ef76a1b206c))
* **go:** update module github.com/klauspost/compress (v1.20.5 → v1.21.0) ([#406](https://github.com/woodleighschool/stemma/issues/406)) ([b3c3ecd](https://github.com/woodleighschool/stemma/commit/b3c3ecda6cea0f5e8473b9bc2deaea8ad3016712))
* **go:** update module github.com/mattn/go-runewidth (v0.0.31 → v0.0.32) ([#387](https://github.com/woodleighschool/stemma/issues/387)) ([40a91cf](https://github.com/woodleighschool/stemma/commit/40a91cfc3f4d432676d7a11695614e18eeed82d9))
* **go:** update module github.com/mattn/go-runewidth (v0.0.32 → v0.0.33) ([#400](https://github.com/woodleighschool/stemma/issues/400)) ([3c17188](https://github.com/woodleighschool/stemma/commit/3c17188840ad237159f0f266edb87c92462d175b))
* **go:** update module github.com/mattn/go-runewidth (v0.0.33 → v0.0.34) ([#425](https://github.com/woodleighschool/stemma/issues/425)) ([e1d510c](https://github.com/woodleighschool/stemma/commit/e1d510c363fee50d51f4e7c43993994959335591))
* **go:** update module github.com/microsoft/kiota-abstractions-go (v1.12.1 → v1.12.2) ([#327](https://github.com/woodleighschool/stemma/issues/327)) ([ebd675c](https://github.com/woodleighschool/stemma/commit/ebd675c7cb020f173671c6fbf9693157b84a96c0))
* **go:** update module github.com/microsoft/kiota-abstractions-go (v1.12.2 → v1.12.3) ([#351](https://github.com/woodleighschool/stemma/issues/351)) ([7f25a96](https://github.com/woodleighschool/stemma/commit/7f25a96ee318bcdaa29a45cb4a8225ff82d7e0ee))
* **go:** update module github.com/microsoft/kiota-abstractions-go (v1.12.3 → v1.12.4) ([#381](https://github.com/woodleighschool/stemma/issues/381)) ([5795335](https://github.com/woodleighschool/stemma/commit/5795335d384263b1796c7a40abe55548dde90622))
* **go:** update module github.com/microsoft/kiota-http-go (v1.6.1 → v1.7.0) ([#331](https://github.com/woodleighschool/stemma/issues/331)) ([a1862e1](https://github.com/woodleighschool/stemma/commit/a1862e1e9ccc6e8a7312716349f8c109e93b1999))
* **go:** update module github.com/microsoft/kiota-http-go (v1.7.0 → v1.7.1) ([#352](https://github.com/woodleighschool/stemma/issues/352)) ([bb75301](https://github.com/woodleighschool/stemma/commit/bb753017f0e231622a00f540eab7c94b5b789e98))
* **go:** update module github.com/microsoft/kiota-http-go (v1.7.1 → v1.7.2) ([#382](https://github.com/woodleighschool/stemma/issues/382)) ([168a773](https://github.com/woodleighschool/stemma/commit/168a7734227526b414328d7d8634289b597ec327))
* **go:** update module github.com/microsoft/kiota-serialization-form-go (v1.1.7 → v1.1.8) ([#328](https://github.com/woodleighschool/stemma/issues/328)) ([8c14deb](https://github.com/woodleighschool/stemma/commit/8c14deb1bb5e432a6f43d9a6f35096aee7c746b6))
* **go:** update module github.com/microsoft/kiota-serialization-form-go (v1.1.8 → v1.1.9) ([#383](https://github.com/woodleighschool/stemma/issues/383)) ([09c3afe](https://github.com/woodleighschool/stemma/commit/09c3afe2ec58da0bd71fd0330f10c7f114a2cbad))
* **go:** update module github.com/microsoft/kiota-serialization-json-go (v1.1.5 → v1.1.6) ([#353](https://github.com/woodleighschool/stemma/issues/353)) ([642d934](https://github.com/woodleighschool/stemma/commit/642d93419a82ee91118a153a5ca0d713affa76bf))
* **go:** update module github.com/microsoft/kiota-serialization-json-go (v1.1.6 → v1.1.7) ([#384](https://github.com/woodleighschool/stemma/issues/384)) ([239a63b](https://github.com/woodleighschool/stemma/commit/239a63b8ffd3e1d0c642a567f0311444023c5d49))
* **go:** update module github.com/microsoft/kiota-serialization-multipart-go (v1.1.5 → v1.1.6) ([#312](https://github.com/woodleighschool/stemma/issues/312)) ([3a1db3d](https://github.com/woodleighschool/stemma/commit/3a1db3d14f909958c4a00503b9c028a8662c0e5c))
* **go:** update module github.com/microsoft/kiota-serialization-multipart-go (v1.1.6 → v1.1.7) ([#329](https://github.com/woodleighschool/stemma/issues/329)) ([d873dc1](https://github.com/woodleighschool/stemma/commit/d873dc1992b9eace2115b2ec6bc72cc166035eb9))
* **go:** update module github.com/microsoft/kiota-serialization-text-go (v1.1.7 → v1.1.8) ([#330](https://github.com/woodleighschool/stemma/issues/330)) ([a11ba16](https://github.com/woodleighschool/stemma/commit/a11ba1649481df62c3c7eb4f75b3886b7bc56020))
* **go:** update module github.com/modelcontextprotocol/go-sdk (0fa5e84 → ed66761) ([#318](https://github.com/woodleighschool/stemma/issues/318)) ([6475666](https://github.com/woodleighschool/stemma/commit/6475666ecd19ddf73adb5ac746c55afcf3420df5))
* **go:** update module github.com/modelcontextprotocol/go-sdk (328036e → 0fa5e84) ([#314](https://github.com/woodleighschool/stemma/issues/314)) ([f28225c](https://github.com/woodleighschool/stemma/commit/f28225c08e61a99f53bf0f6fdb99f73864081a7c))
* **go:** update module github.com/modelcontextprotocol/go-sdk (v1.8.1-0.20261116114129-ed667612c119 → v1.9.0-pre.1) ([#323](https://github.com/woodleighschool/stemma/issues/323)) ([9bd68d7](https://github.com/woodleighschool/stemma/commit/9bd68d7f90a7e587d2657a53572e5b94b18d0dd6))
* **go:** update module github.com/modelcontextprotocol/go-sdk (v1.9.0 → v1.9.1) ([#378](https://github.com/woodleighschool/stemma/issues/378)) ([77b0066](https://github.com/woodleighschool/stemma/commit/77b00662df400519e9f9eabef087bc9e943f21c4))
* **go:** update module github.com/modelcontextprotocol/go-sdk (v1.9.0-pre.1 → v1.9.0) ([#360](https://github.com/woodleighschool/stemma/issues/360)) ([cab37c7](https://github.com/woodleighschool/stemma/commit/cab37c7bcafdd47a382d81509e74d51b459050b8))
* **go:** update module github.com/ncruces/go-sqlite3 (v0.37.0 → v0.38.0) ([#338](https://github.com/woodleighschool/stemma/issues/338)) ([d9a5b15](https://github.com/woodleighschool/stemma/commit/d9a5b1581733aa405eb365eaa75ba0fb5e577630))
* **go:** update module github.com/ncruces/go-sqlite3 (v0.38.0 → v0.38.1) ([#348](https://github.com/woodleighschool/stemma/issues/348)) ([acb5d88](https://github.com/woodleighschool/stemma/commit/acb5d88935444dd02b360635789ba9c5ec2b1e0d))
* **go:** update module github.com/ncruces/go-sqlite3 (v0.38.1 → v0.38.2) ([#361](https://github.com/woodleighschool/stemma/issues/361)) ([ac558b2](https://github.com/woodleighschool/stemma/commit/ac558b214cc61e5b58c7e268de6021dfb9f744ac))
* **go:** update module github.com/ncruces/go-sqlite3 (v0.38.2 → v0.39.0) ([#396](https://github.com/woodleighschool/stemma/issues/396)) ([7c59db9](https://github.com/woodleighschool/stemma/commit/7c59db950f0565286d28e9dd1da93ff0f6c59130))
* **go:** update module github.com/oras-project/oras-go/v3 (v3.0.0 → v3.1.0) ([#368](https://github.com/woodleighschool/stemma/issues/368)) ([7b894a5](https://github.com/woodleighschool/stemma/commit/7b894a59837965482de9c2c5e7bbae9eeff30634))
* **go:** update module github.com/sassoftware/relic/v8 (v8.2.0 → v8.3.0) ([#373](https://github.com/woodleighschool/stemma/issues/373)) ([d0053b1](https://github.com/woodleighschool/stemma/commit/d0053b1abbc12b235f5af6603bcc5dfd869c1715))
* **go:** update module github.com/sassoftware/relic/v8 (v8.3.0 → v8.3.1) ([#394](https://github.com/woodleighschool/stemma/issues/394)) ([73aacd4](https://github.com/woodleighschool/stemma/commit/73aacd418369e33405f4c05bfd49b8da3295a445))
* **go:** update module github.com/sergi/go-diff (v1.4.0 → v1.4.4) ([#320](https://github.com/woodleighschool/stemma/issues/320)) ([bf13f20](https://github.com/woodleighschool/stemma/commit/bf13f20a69d3692ad6006acd5baf5b23f1613d23))
* **go:** update module github.com/sergi/go-diff (v1.4.4 → v1.4.5) ([#322](https://github.com/woodleighschool/stemma/issues/322)) ([b1531cd](https://github.com/woodleighschool/stemma/commit/b1531cdb89b3998c271be11d4c0cfffb35352ad7))
* **go:** update module github.com/smallstep/pkcs7 (v0.2.3 → v0.3.0) ([#408](https://github.com/woodleighschool/stemma/issues/408)) ([73d4c5e](https://github.com/woodleighschool/stemma/commit/73d4c5e72d1dde3272eb77de48b77757188d5517))
* **go:** update module github.com/ulikunitz/xz (v0.5.17 → v0.5.18) ([#355](https://github.com/woodleighschool/stemma/issues/355)) ([bd6f3b8](https://github.com/woodleighschool/stemma/commit/bd6f3b8f873274295bfa0c9df08c3ae28fd98431))
* **go:** update module golang.org/x/image (v0.48.0 → v0.49.0) ([#391](https://github.com/woodleighschool/stemma/issues/391)) ([41d5f92](https://github.com/woodleighschool/stemma/commit/41d5f9200def64043d56eff9cb21f82c17946c32))
* **go:** update module golang.org/x/net (v0.62.0 → v0.63.0) ([#332](https://github.com/woodleighschool/stemma/issues/332)) ([4543b80](https://github.com/woodleighschool/stemma/commit/4543b80a82e2473f587f93707a6fc54004683841))
* **go:** update module golang.org/x/net (v0.63.0 → v0.65.0) ([#388](https://github.com/woodleighschool/stemma/issues/388)) ([d3b3249](https://github.com/woodleighschool/stemma/commit/d3b32498a15b13d08a3abd0efab8e725f05d375b))
* **icon:** request Retina artwork at the intended point size ([c15355c](https://github.com/woodleighschool/stemma/commit/c15355c35922947577277ae0eabcb2d07ac7f224))
* **intune:** explain rejected credentials without exposing token responses ([0d410c0](https://github.com/woodleighschool/stemma/commit/0d410c003bf760cd3f1598bc32cf71bf6aab56ec))
* **intune:** identify app discovery failures in plans ([b45d242](https://github.com/woodleighschool/stemma/commit/b45d2422a92c08df25104c222149ba3a2bdbdf77))
* keep plugin locks and package metadata stable across umasks ([65fadee](https://github.com/woodleighschool/stemma/commit/65fadee8ecc943452d26e70f2b2288bc5d845a8c))
* **lock:** resolve relative inputs against their own documents ([18206b8](https://github.com/woodleighschool/stemma/commit/18206b8be18d6516db859c244445cda79697d9f9))
* **pkgbuild:** normalize copied symlink modes across hosts ([e78d7c8](https://github.com/woodleighschool/stemma/commit/e78d7c8ef2f441ae36aae834cd1fc8435b5a5b6d))
* **source:** identify failed redirects beyond connection setup ([14dbe1d](https://github.com/woodleighschool/stemma/commit/14dbe1dff5dd05186e16df5a29f0a1c7c4096628))
* **source:** identify the download host on connection failures ([011211c](https://github.com/woodleighschool/stemma/commit/011211c41423bf300f5a5f1d3f961d5d18a83355))
* **source:** respect GitHub quota after checking the release cache ([139c470](https://github.com/woodleighschool/stemma/commit/139c4704c630cd8ef32041e40fd84229d28eb0db))
* **woodstar:** compare decoded script text across JSON encoders ([517ddda](https://github.com/woodleighschool/stemma/commit/517ddda311335ecf0b2aeee11572fe9b96b7bfae))
* **woodstar:** report safe HTTP status codes and document label access ([7e3cb21](https://github.com/woodleighschool/stemma/commit/7e3cb21d5f2bf56aaf879d1f2a4446ff5fd08b12))


### Performance Improvements

* **intune:** package leased content without snapshots ([fe887b3](https://github.com/woodleighschool/stemma/commit/fe887b3bdf403de21c0c446232361d1b04868a2f))
* **lock:** share identical input requests across concurrent acquisitions ([2710bd6](https://github.com/woodleighschool/stemma/commit/2710bd6172cf93400a943ef0bd31d78c5142e50e))
* read cached content in place instead of copying it ([bed49b2](https://github.com/woodleighschool/stemma/commit/bed49b2a5dab906696236ef3ea2f24df9492718d))
* **source:** hash unchanged local inputs without rewriting them ([1b75dc9](https://github.com/woodleighschool/stemma/commit/1b75dc9106f139a82cdf09a89eb0e8e97a0d3587))

## [0.12.4](https://github.com/woodleighschool/stemma/compare/v0.12.3...v0.12.4) (2026-11-11)


### Bug Fixes

* **build:** exclude MIT-0 asm from license collection ([1d574b1](https://github.com/woodleighschool/stemma/commit/1d574b18aa30da9cecff716b7d643d356cb04d8f))
* **cache:** use operation versions for preparation ([20bfcec](https://github.com/woodleighschool/stemma/commit/20bfcec0ba7d840b13f3af6bfa1b6aa11cb7a260))
* **engine:** isolate signature derivation from preparation cache ([ebd224b](https://github.com/woodleighschool/stemma/commit/ebd224beeb027dd7d16dd3c28f0b25107dfe1208))
* **engine:** log failed destination results ([bfe4d6f](https://github.com/woodleighschool/stemma/commit/bfe4d6fc6c1d40898861deac8b7e2b39f2371a3a))
* **engine:** preserve granular publication progress ([9db84dd](https://github.com/woodleighschool/stemma/commit/9db84ddff770723330acae3addd1856176b4c455))
* **go:** update module github.com/azure/azure-sdk-for-go/sdk/storage/azblob (v1.8.2 → v1.8.3) ([#277](https://github.com/woodleighschool/stemma/issues/277)) ([8c235a1](https://github.com/woodleighschool/stemma/commit/8c235a11e5406360038c0d36881ef4dcafe9ff77))
* **go:** update module github.com/gofrs/flock (v0.13.1 → v0.13.2) ([#295](https://github.com/woodleighschool/stemma/issues/295)) ([d9552af](https://github.com/woodleighschool/stemma/commit/d9552af661256312689e667a938f44b36cf26f2f))
* **go:** update module github.com/jferrl/go-githubauth (v1.11.0 → v1.12.0) ([#276](https://github.com/woodleighschool/stemma/issues/276)) ([09aeb48](https://github.com/woodleighschool/stemma/commit/09aeb485fe040f04241e3dfecb258c965858512c))
* **go:** update module github.com/klauspost/compress (v1.20.3 → v1.20.4) ([#303](https://github.com/woodleighschool/stemma/issues/303)) ([ef645f3](https://github.com/woodleighschool/stemma/commit/ef645f3889b91330e13b61efc1afa339b966b65a))
* **go:** update module github.com/microsoft/kiota-abstractions-go (v1.12.0 → v1.12.1) ([#290](https://github.com/woodleighschool/stemma/issues/290)) ([5c8b4b5](https://github.com/woodleighschool/stemma/commit/5c8b4b5cca93b5ff839606bedef54d44c00ff635))
* **go:** update module github.com/microsoft/kiota-http-go (v1.6.0 → v1.6.1) ([#305](https://github.com/woodleighschool/stemma/issues/305)) ([74ca0ec](https://github.com/woodleighschool/stemma/commit/74ca0ecab485ca5b92c51a2516f7f2aa98d3c968))
* **go:** update module github.com/microsoft/kiota-serialization-form-go (v1.1.6 → v1.1.7) ([#306](https://github.com/woodleighschool/stemma/issues/306)) ([43ec34a](https://github.com/woodleighschool/stemma/commit/43ec34ad5640c8f91d6cecd059334435741cfcb0))
* **go:** update module github.com/microsoft/kiota-serialization-text-go (v1.1.6 → v1.1.7) ([#291](https://github.com/woodleighschool/stemma/issues/291)) ([3bb5af2](https://github.com/woodleighschool/stemma/commit/3bb5af2a5354d83dcd96cf75d0fc308184ce3c3a))
* **go:** update module github.com/modelcontextprotocol/go-sdk (0e849cb → 1c41d45) ([#301](https://github.com/woodleighschool/stemma/issues/301)) ([42cccae](https://github.com/woodleighschool/stemma/commit/42cccaeb921920e40e9c645e219a8f48e5f3bf17))
* **go:** update module github.com/modelcontextprotocol/go-sdk (1c41d45 → 328036e) ([#302](https://github.com/woodleighschool/stemma/issues/302)) ([0e66b7f](https://github.com/woodleighschool/stemma/commit/0e66b7f6e3fe6eb89efc0d3e7b31d62427c2a921))
* **go:** update module github.com/modelcontextprotocol/go-sdk (449d945 → df0f295) ([#288](https://github.com/woodleighschool/stemma/issues/288)) ([7f3d935](https://github.com/woodleighschool/stemma/commit/7f3d9357485cc761b314db84cb29ca5a92ed6fa9))
* **go:** update module github.com/modelcontextprotocol/go-sdk (caa354d → 449d945) ([#285](https://github.com/woodleighschool/stemma/issues/285)) ([4fc3f95](https://github.com/woodleighschool/stemma/commit/4fc3f951fcf12a8282da212ff68bcbca8ad1355d))
* **go:** update module github.com/modelcontextprotocol/go-sdk (df0f295 → 0e849cb) ([#296](https://github.com/woodleighschool/stemma/issues/296)) ([f557605](https://github.com/woodleighschool/stemma/commit/f557605f536da185caee2f2065b0f43fd4b65e52))
* **go:** update module github.com/modelcontextprotocol/go-sdk (f91620f → caa354d) ([#274](https://github.com/woodleighschool/stemma/issues/274)) ([96dcfc9](https://github.com/woodleighschool/stemma/commit/96dcfc9285c7ee66994fbc53ba42c2f3b1e20fc8))
* **go:** update module github.com/ncruces/go-sqlite3 (v0.36.0 → v0.37.0) ([#293](https://github.com/woodleighschool/stemma/issues/293)) ([36e1a05](https://github.com/woodleighschool/stemma/commit/36e1a05d8ac84546dd0f5606a093309cfcb34cbc))
* **go:** update module go.yaml.in/yaml/v4 (v4.0.0-rc.7 → v4.0.0-rc.8) ([#272](https://github.com/woodleighschool/stemma/issues/272)) ([6fa1b63](https://github.com/woodleighschool/stemma/commit/6fa1b63e0bbffd5013c582942aad8f431011006f))
* **go:** update module go.yaml.in/yaml/v4 (v4.0.0-rc.8 → v4.0.0-rc.9) ([#275](https://github.com/woodleighschool/stemma/issues/275)) ([28485e4](https://github.com/woodleighschool/stemma/commit/28485e4be09dc15aa0ba1232f695b3fc63406d9a))
* **go:** update module golang.org/x/image (v0.47.0 → v0.48.0) ([#307](https://github.com/woodleighschool/stemma/issues/307)) ([501d85f](https://github.com/woodleighschool/stemma/commit/501d85f31ca15d66e9e41b7f9b753fda839028b9))
* **go:** update module golang.org/x/oauth2 (v0.37.0 → v0.38.0) ([#298](https://github.com/woodleighschool/stemma/issues/298)) ([5f778d0](https://github.com/woodleighschool/stemma/commit/5f778d02d02b49864edb794b8dd7c267fdcceaa1))
* **go:** update module golang.org/x/sync (v0.24.0 → v0.25.0) ([#299](https://github.com/woodleighschool/stemma/issues/299)) ([2b58fef](https://github.com/woodleighschool/stemma/commit/2b58fefbd27fd45db2422c203e6382d3acd81a29))
* **go:** update module golang.org/x/sys (v0.49.0 → v0.50.0) ([#300](https://github.com/woodleighschool/stemma/issues/300)) ([e5786ff](https://github.com/woodleighschool/stemma/commit/e5786ffb958d063db5936de75add1416073c1699))
* **go:** update module golang.org/x/term (v0.47.0 → v0.48.0) ([#308](https://github.com/woodleighschool/stemma/issues/308)) ([c2842ae](https://github.com/woodleighschool/stemma/commit/c2842ae275d443369ecc2bc9db971a4ae3a4fd12))
* **plugin:** accept responses after pipe drain timeout ([eb50fc6](https://github.com/woodleighschool/stemma/commit/eb50fc6ede03bfa1c1118437bca326e5eb10012c))
* **source:** accept newer winget minor schemas ([67f0c26](https://github.com/woodleighschool/stemma/commit/67f0c262595829ccc1a88ea72e70184085b8d1ee))
* **windows:** allow preparation without destinations ([b2d31ae](https://github.com/woodleighschool/stemma/commit/b2d31ae71f51b5deb4f2198714a4d362a6118751))


### Performance Improvements

* **engine:** bound parallel resource preparation ([24c8e64](https://github.com/woodleighschool/stemma/commit/24c8e64f7b202ce7b212b720ddcda1ebc35d5c33))
* **engine:** reconcile destinations once per apply ([1ee32c5](https://github.com/woodleighschool/stemma/commit/1ee32c567ffa029ed8da7a042b92eba8e0711d47))
* **engine:** release preparation leases after storing outputs ([a020ad0](https://github.com/woodleighschool/stemma/commit/a020ad05d9c07fdaf74ebc29b2f50f94f5d26fbc))
* **engine:** remove redundant resolver validation calls ([03ac173](https://github.com/woodleighschool/stemma/commit/03ac173072974944961bd9126738ae0ffcca92ef))
* **intunewin:** validate setup trees without compression ([7193877](https://github.com/woodleighschool/stemma/commit/7193877987efe046bcd38baf9c7c6af3240b74cc))

## [0.12.3](https://github.com/woodleighschool/stemma/compare/v0.12.2...v0.12.3) (2026-11-05)


### Bug Fixes

* **go:** update module cel.dev/cel-go (v0.33.1 → v0.33.2) ([#260](https://github.com/woodleighschool/stemma/issues/260)) ([7e8892a](https://github.com/woodleighschool/stemma/commit/7e8892aa639bf35e0ba87dcdead604c630d7f5ad))
* **go:** update module github.com/jferrl/go-githubauth (v1.9.1 → v1.11.0) ([#262](https://github.com/woodleighschool/stemma/issues/262)) ([ff25bf8](https://github.com/woodleighschool/stemma/commit/ff25bf8ff10624b6cb2ae4999d250a10445a6a73))
* **go:** update module github.com/modelcontextprotocol/go-sdk (5f942ea → f91620f) ([#270](https://github.com/woodleighschool/stemma/issues/270)) ([665b64b](https://github.com/woodleighschool/stemma/commit/665b64b7551cf1628fd994aa1081763d39ecd2d1))
* **go:** update module github.com/modelcontextprotocol/go-sdk (7c39fb1 → ef18c16) ([#266](https://github.com/woodleighschool/stemma/issues/266)) ([5831cfb](https://github.com/woodleighschool/stemma/commit/5831cfb10398a9b604d40fa38b65657069b0aa70))
* **go:** update module github.com/modelcontextprotocol/go-sdk (eafb671 → 7c39fb1) ([#258](https://github.com/woodleighschool/stemma/issues/258)) ([1220508](https://github.com/woodleighschool/stemma/commit/1220508b75d744b28bc3f9fe3e5314d98854bf98))
* **go:** update module github.com/modelcontextprotocol/go-sdk (ef18c16 → 5f942ea) ([#268](https://github.com/woodleighschool/stemma/issues/268)) ([cc73dd0](https://github.com/woodleighschool/stemma/commit/cc73dd0c50bafe567dcef69c6df73ac489b231e9))
* **go:** update module github.com/ncruces/go-sqlite3 (v0.35.6 → v0.36.0) ([#263](https://github.com/woodleighschool/stemma/issues/263)) ([68f9ddb](https://github.com/woodleighschool/stemma/commit/68f9ddbb52d464e526f726f8513df7411faa9a84))
* **go:** update module github.com/oras-project/oras-go/v3 (v3.0.0-rc.4 → v3.0.0) ([#271](https://github.com/woodleighschool/stemma/issues/271)) ([61e40c3](https://github.com/woodleighschool/stemma/commit/61e40c3f25987bfef9a64b5c0f60587fa43ea3e4))
* **go:** update module go.yaml.in/yaml/v4 (v4.0.0-rc.6 → v4.0.0-rc.7) ([#269](https://github.com/woodleighschool/stemma/issues/269)) ([2bade4a](https://github.com/woodleighschool/stemma/commit/2bade4a79909850bf7f112d4e9fd68d93d581395))
* **jamf:** bound processing and recover uploads ([3be3bde](https://github.com/woodleighschool/stemma/commit/3be3bde586a061f0ff7a383d08d7f06dfaa678e6))

## [0.12.2](https://github.com/woodleighschool/stemma/compare/v0.12.1...v0.12.2) (2026-11-03)


### Bug Fixes

* **go:** update module github.com/modelcontextprotocol/go-sdk (468d072 → eafb671) ([#255](https://github.com/woodleighschool/stemma/issues/255)) ([4a89dd1](https://github.com/woodleighschool/stemma/commit/4a89dd1219397d29aae88f7e0d931483b1d389cd))
* **go:** update module github.com/modelcontextprotocol/go-sdk (46a62b3 → 468d072) ([#253](https://github.com/woodleighschool/stemma/issues/253)) ([da27aec](https://github.com/woodleighschool/stemma/commit/da27aec0e7875de856508b6ea0afcf6f8d859619))
* **go:** update module github.com/modelcontextprotocol/go-sdk (51e4f98 → 46a62b3) ([#252](https://github.com/woodleighschool/stemma/issues/252)) ([ea6c814](https://github.com/woodleighschool/stemma/commit/ea6c8145f9a9109217b42ceb3b7326903da90500))
* **go:** update module github.com/modelcontextprotocol/go-sdk (c15e86b → 51e4f98) ([#250](https://github.com/woodleighschool/stemma/issues/250)) ([0e86379](https://github.com/woodleighschool/stemma/commit/0e863794c2547c0f2173566d1b9d4f5a11c5acc7))
* **jamf:** refresh cloud inventory before verifying uploads ([c3efd78](https://github.com/woodleighschool/stemma/commit/c3efd78e199b02224619646214d5409cef21541d))
* **plugins:** annotate platform manifests ([720404d](https://github.com/woodleighschool/stemma/commit/720404d0bca15de074ac1a686d6339a8cf691794))

## [0.12.1](https://github.com/woodleighschool/stemma/compare/v0.12.0...v0.12.1) (2026-10-29)


### Bug Fixes

* generate schema from operation contracts ([ee8d711](https://github.com/woodleighschool/stemma/commit/ee8d7119695d688f02b25fdc528617bec74e892c))
* **go:** update module github.com/microsoft/kiota-abstractions-go (v1.11.4 → v1.12.0) ([#247](https://github.com/woodleighschool/stemma/issues/247)) ([0d27a47](https://github.com/woodleighschool/stemma/commit/0d27a47e68672895e42581ab359c2e4763852781))
* **go:** update module github.com/modelcontextprotocol/go-sdk (2b2c53b → c15e86b) ([#248](https://github.com/woodleighschool/stemma/issues/248)) ([062c067](https://github.com/woodleighschool/stemma/commit/062c0671d45fec5de1e1b9463d1f59ca66c9384b))
* **go:** update module github.com/modelcontextprotocol/go-sdk (3a46369 → 2b2c53b) ([#244](https://github.com/woodleighschool/stemma/issues/244)) ([852d38e](https://github.com/woodleighschool/stemma/commit/852d38e66bb20efe289a42c894b6d9f38721a257))
* **intune:** support macOS 27 ([d52ad57](https://github.com/woodleighschool/stemma/commit/d52ad577de3ac88274487b5d01620451831bf57e))

## [0.12.0](https://github.com/woodleighschool/stemma/compare/v0.11.2...v0.12.0) (2026-10-28)


### ⚠ BREAKING CHANGES

* **munki:** declare no restart action with None

### Features

* **munki:** support Munki 7.4 package keys ([85a4b90](https://github.com/woodleighschool/stemma/commit/85a4b90e02a5daec97e36dc3c2d5fcaaf00d216b))
* **reconcile:** reuse app tokens for release discovery ([5118257](https://github.com/woodleighschool/stemma/commit/5118257adc8b3cbb41c398c2458830c07a13453e))


### Bug Fixes

* **go:** update module cel.dev/cel-go (v0.32.0 → v0.33.0) ([#236](https://github.com/woodleighschool/stemma/issues/236)) ([dedfa3d](https://github.com/woodleighschool/stemma/commit/dedfa3d8b9bd0a25d1b4f70d9503057f898ae23f))
* **go:** update module cel.dev/cel-go (v0.33.0 → v0.33.1) ([#243](https://github.com/woodleighschool/stemma/issues/243)) ([04665df](https://github.com/woodleighschool/stemma/commit/04665df98ff22f4a4713765d84ab6a2eda240949))
* **go:** update module github.com/bmatcuk/doublestar/v4 (v4.10.3 → v4.10.4) ([#229](https://github.com/woodleighschool/stemma/issues/229)) ([4d05cf7](https://github.com/woodleighschool/stemma/commit/4d05cf7215bb4872b7af3142b4ecf249f4ce51c8))
* **go:** update module github.com/microsoft/kiota-http-go (v1.5.9 → v1.6.0) ([#241](https://github.com/woodleighschool/stemma/issues/241)) ([b05082a](https://github.com/woodleighschool/stemma/commit/b05082a1c62362f90656a8e3fa6b3da64d21275f))
* **go:** update module github.com/microsoft/kiota-serialization-form-go (v1.1.5 → v1.1.6) ([#239](https://github.com/woodleighschool/stemma/issues/239)) ([aff6480](https://github.com/woodleighschool/stemma/commit/aff648058dbbcc8e34e579cfed253bc1c17ee77b))
* **go:** update module github.com/microsoft/kiota-serialization-text-go (v1.1.5 → v1.1.6) ([#235](https://github.com/woodleighschool/stemma/issues/235)) ([7e0469e](https://github.com/woodleighschool/stemma/commit/7e0469e7a3fa439eb51c4c2f853fe3fbcdc79064))
* **go:** update module github.com/modelcontextprotocol/go-sdk (0f33af1 → fa799c5) ([#234](https://github.com/woodleighschool/stemma/issues/234)) ([d4db00a](https://github.com/woodleighschool/stemma/commit/d4db00a187fce11847583a419a282f8497f40d84))
* **go:** update module github.com/modelcontextprotocol/go-sdk (12e768b → 7899792) ([#225](https://github.com/woodleighschool/stemma/issues/225)) ([fb93fc7](https://github.com/woodleighschool/stemma/commit/fb93fc72027ae0f6bb9e21ae3104e0cbb44bdf32))
* **go:** update module github.com/modelcontextprotocol/go-sdk (2e00768 → b42403f) ([#232](https://github.com/woodleighschool/stemma/issues/232)) ([6180868](https://github.com/woodleighschool/stemma/commit/61808685c3a8e659b3867daa6f289512bf1f3f52))
* **go:** update module github.com/modelcontextprotocol/go-sdk (43d2126 → 3a46369) ([#240](https://github.com/woodleighschool/stemma/issues/240)) ([6df3059](https://github.com/woodleighschool/stemma/commit/6df3059e7610c5585aa896fb7eaae949e350f203))
* **go:** update module github.com/modelcontextprotocol/go-sdk (7899792 → 2e00768) ([#226](https://github.com/woodleighschool/stemma/issues/226)) ([b513989](https://github.com/woodleighschool/stemma/commit/b513989400f571ca8eb159ac7b1e6fbea8f1c144))
* **go:** update module github.com/modelcontextprotocol/go-sdk (b42403f → 0f33af1) ([#233](https://github.com/woodleighschool/stemma/issues/233)) ([bc95e96](https://github.com/woodleighschool/stemma/commit/bc95e96baf99cf797ea3b002edbe07702f5de963))
* **go:** update module github.com/modelcontextprotocol/go-sdk (fa799c5 → 43d2126) ([#237](https://github.com/woodleighschool/stemma/issues/237)) ([119d676](https://github.com/woodleighschool/stemma/commit/119d67659d8c3b47c93b50c327b7fd4ba830edd4))
* **go:** update module github.com/oras-project/oras-go/v3 (v3.0.0-rc.2 → v3.0.0-rc.3) ([#221](https://github.com/woodleighschool/stemma/issues/221)) ([d48b08e](https://github.com/woodleighschool/stemma/commit/d48b08ed4dd745abec59c7a54b6a1819f43fbfc8))
* **go:** update module github.com/oras-project/oras-go/v3 (v3.0.0-rc.3 → v3.0.0-rc.4) ([#230](https://github.com/woodleighschool/stemma/issues/230)) ([b5c603d](https://github.com/woodleighschool/stemma/commit/b5c603dc1f2e977b5467f323709ac200d6957189))
* **go:** update module golang.org/x/net (v0.61.0 → v0.62.0) ([#242](https://github.com/woodleighschool/stemma/issues/242)) ([117c363](https://github.com/woodleighschool/stemma/commit/117c36316beb51690f70639f4d7844223cb5f5b5))
* **munki:** declare no restart action with None ([76074fb](https://github.com/woodleighschool/stemma/commit/76074fba0a5a649c089bd204707e0792a5393f2e))
* **munki:** truncate pkginfo document sizes to whole KiB ([b5e4507](https://github.com/woodleighschool/stemma/commit/b5e450783a94d59b4c785c3bcc8617640b969f56))

## [0.11.2](https://github.com/woodleighschool/stemma/compare/v0.11.1...v0.11.2) (2026-10-22)


### Bug Fixes

* **go:** update module github.com/azure/azure-sdk-for-go/sdk/azidentity (v1.14.1 → v1.15.0) ([#188](https://github.com/woodleighschool/stemma/issues/188)) ([8c328a2](https://github.com/woodleighschool/stemma/commit/8c328a2efc55d8b95982041c9cf21e120364a7e9))
* **go:** update module github.com/ebitengine/purego (v0.11.1 → v0.11.2) ([#202](https://github.com/woodleighschool/stemma/issues/202)) ([70a8120](https://github.com/woodleighschool/stemma/commit/70a8120a3ea482a9f94099b676a74e10003ec114))
* **go:** update module github.com/google/go-github/v92 (40091e2 → e754d2c) ([#175](https://github.com/woodleighschool/stemma/issues/175)) ([0266fdc](https://github.com/woodleighschool/stemma/commit/0266fdc1d840cd57cc9a35c14265ca3938a7e0c0))
* **go:** update module github.com/google/go-github/v92 (70b9759 → c273cd8) ([#184](https://github.com/woodleighschool/stemma/issues/184)) ([14df5da](https://github.com/woodleighschool/stemma/commit/14df5da302b7b67e8da1325543e7641c03769e39))
* **go:** update module github.com/google/go-github/v92 (e754d2c → 70b9759) ([#182](https://github.com/woodleighschool/stemma/issues/182)) ([3f47caa](https://github.com/woodleighschool/stemma/commit/3f47caa5c7cc000fdab17254a68820cfaed06935))
* **go:** update module github.com/google/go-github/v92 (v92.0.1-0.20261013233148-c273cd8137bd → v93.0.0) ([#199](https://github.com/woodleighschool/stemma/issues/199)) ([4a0bb40](https://github.com/woodleighschool/stemma/commit/4a0bb405a33a4f321391bbbbca8f3dfcbf614ab5))
* **go:** update module github.com/microsoft/kiota-abstractions-go (v1.11.1 → v1.11.2) ([#190](https://github.com/woodleighschool/stemma/issues/190)) ([9d8c057](https://github.com/woodleighschool/stemma/commit/9d8c0577cf7df3e692299d23165689232eaedbd7))
* **go:** update module github.com/microsoft/kiota-abstractions-go (v1.11.2 → v1.11.3) ([#204](https://github.com/woodleighschool/stemma/issues/204)) ([1e6416b](https://github.com/woodleighschool/stemma/commit/1e6416bcdf8ce1e61cc14bcd2850f56d5604c7bd))
* **go:** update module github.com/microsoft/kiota-abstractions-go (v1.11.3 → v1.11.4) ([#215](https://github.com/woodleighschool/stemma/issues/215)) ([17b07f9](https://github.com/woodleighschool/stemma/commit/17b07f9ed116a1460234e13affc472225f1037e4))
* **go:** update module github.com/microsoft/kiota-http-go (v1.5.7 → v1.5.8) ([#191](https://github.com/woodleighschool/stemma/issues/191)) ([b16a8e3](https://github.com/woodleighschool/stemma/commit/b16a8e3c5e19ae4b1f95e9e481fe48fb2acc153d))
* **go:** update module github.com/microsoft/kiota-http-go (v1.5.8 → v1.5.9) ([#207](https://github.com/woodleighschool/stemma/issues/207)) ([59a005e](https://github.com/woodleighschool/stemma/commit/59a005ef1ee03c896f3c226ff32cc320594e23ca))
* **go:** update module github.com/microsoft/kiota-serialization-form-go (v1.1.3 → v1.1.4) ([#187](https://github.com/woodleighschool/stemma/issues/187)) ([5e5e83d](https://github.com/woodleighschool/stemma/commit/5e5e83de5a1eb8a2f2aae74e67f087ea1da74561))
* **go:** update module github.com/microsoft/kiota-serialization-form-go (v1.1.4 → v1.1.5) ([#216](https://github.com/woodleighschool/stemma/issues/216)) ([fc240f2](https://github.com/woodleighschool/stemma/commit/fc240f2c7b3d30722c1390840f75c3a8b465a1ad))
* **go:** update module github.com/microsoft/kiota-serialization-json-go (v1.1.4 → v1.1.5) ([#192](https://github.com/woodleighschool/stemma/issues/192)) ([34e800d](https://github.com/woodleighschool/stemma/commit/34e800dc915c45ee95bac0a9845389472106112f))
* **go:** update module github.com/microsoft/kiota-serialization-multipart-go (v1.1.2 → v1.1.3) ([#210](https://github.com/woodleighschool/stemma/issues/210)) ([b2e6d4b](https://github.com/woodleighschool/stemma/commit/b2e6d4bca175fa22f1cc3be6b3cd9d31bd28848d))
* **go:** update module github.com/microsoft/kiota-serialization-multipart-go (v1.1.3 → v1.1.4) ([#217](https://github.com/woodleighschool/stemma/issues/217)) ([4cf2b17](https://github.com/woodleighschool/stemma/commit/4cf2b176f51c1bd62a39eca0f0315ad23d0088e4))
* **go:** update module github.com/microsoft/kiota-serialization-text-go (v1.1.3 → v1.1.4) ([#193](https://github.com/woodleighschool/stemma/issues/193)) ([a6f1908](https://github.com/woodleighschool/stemma/commit/a6f19086ac68d5feff19ab15a755d2adb181bb5a))
* **go:** update module github.com/modelcontextprotocol/go-sdk (12c67a6 → d1a225e) ([#172](https://github.com/woodleighschool/stemma/issues/172)) ([50ba1a9](https://github.com/woodleighschool/stemma/commit/50ba1a9bd0f03ca6ab86ddfaac39c220e2c525d0))
* **go:** update module github.com/modelcontextprotocol/go-sdk (25f4880 → 3ebc6d1) ([#209](https://github.com/woodleighschool/stemma/issues/209)) ([3bedbea](https://github.com/woodleighschool/stemma/commit/3bedbeaaefce3ad116568b488607048131969077))
* **go:** update module github.com/modelcontextprotocol/go-sdk (3e9d812 → 25f4880) ([#208](https://github.com/woodleighschool/stemma/issues/208)) ([dba6cd1](https://github.com/woodleighschool/stemma/commit/dba6cd1c2f7c8808e2e73f439f527c65aa9367ad))
* **go:** update module github.com/modelcontextprotocol/go-sdk (3ebc6d1 → 12e768b) ([#213](https://github.com/woodleighschool/stemma/issues/213)) ([bfb4ecb](https://github.com/woodleighschool/stemma/commit/bfb4ecbad7ba0784a20c2c9e85c83f34d20c06bf))
* **go:** update module github.com/modelcontextprotocol/go-sdk (452ac5a → 12c67a6) ([#170](https://github.com/woodleighschool/stemma/issues/170)) ([0dfab75](https://github.com/woodleighschool/stemma/commit/0dfab7558f5e70737fc560992f597999fa198501))
* **go:** update module github.com/modelcontextprotocol/go-sdk (7cdd99f → 3e9d812) ([#183](https://github.com/woodleighschool/stemma/issues/183)) ([67d94fa](https://github.com/woodleighschool/stemma/commit/67d94fa9de64838f21564a1e6544acbc8be13597))
* **go:** update module github.com/modelcontextprotocol/go-sdk (8c761a2 → d1a225e) ([#173](https://github.com/woodleighschool/stemma/issues/173)) ([0152570](https://github.com/woodleighschool/stemma/commit/0152570ba7788b577ae39270eea886c27f603257))
* **go:** update module github.com/modelcontextprotocol/go-sdk (b04b49e → 7cdd99f) ([#178](https://github.com/woodleighschool/stemma/issues/178)) ([2acf644](https://github.com/woodleighschool/stemma/commit/2acf644cd8f7b58c66cd2a2ed7bfdd4eb5256ec6))
* **go:** update module github.com/modelcontextprotocol/go-sdk (b5d319b → b04b49e) ([#177](https://github.com/woodleighschool/stemma/issues/177)) ([eadeaef](https://github.com/woodleighschool/stemma/commit/eadeaef100d643fc699b5956807ee5257dd671b3))
* **go:** update module github.com/modelcontextprotocol/go-sdk (d1a225e → b5d319b) ([#174](https://github.com/woodleighschool/stemma/issues/174)) ([7952523](https://github.com/woodleighschool/stemma/commit/795252380d3831bfb6a779532ad57215535b348d))
* **go:** update module github.com/oras-project/oras-go/v3 (v3.0.0-rc.1.0.20260925203640-cb6d6dc79f83 → v3.0.0-rc.2) ([#186](https://github.com/woodleighschool/stemma/issues/186)) ([293ab4f](https://github.com/woodleighschool/stemma/commit/293ab4f5e7f66dce3c1247198690832b18569c8b))
* **npm:** update react runtime (19.3.0 → 19.3.1) ([#194](https://github.com/woodleighschool/stemma/issues/194)) ([b26c82c](https://github.com/woodleighschool/stemma/commit/b26c82cf2d8aea23b25192f584cbb55bed5d62da))

## [0.11.1](https://github.com/woodleighschool/stemma/compare/v0.11.0...v0.11.1) (2026-10-12)


### Bug Fixes

* **git:** disable signing for managed commits ([71aaaa0](https://github.com/woodleighschool/stemma/commit/71aaaa06b8b2a697c1efe2833bf09c8cbf7692cb))
* **go:** update module github.com/bmatcuk/doublestar/v4 (v4.10.2 → v4.10.3) ([#166](https://github.com/woodleighschool/stemma/issues/166)) ([c287ba7](https://github.com/woodleighschool/stemma/commit/c287ba76075338bcf166d38c25ee18640ddb3db9))
* **go:** update module github.com/klauspost/compress (v1.20.1 → v1.20.3) ([#169](https://github.com/woodleighschool/stemma/issues/169)) ([2d02722](https://github.com/woodleighschool/stemma/commit/2d027221f66d4c141574d998df5fee21ea00c489))
* **go:** update module github.com/modelcontextprotocol/go-sdk (944ac19 → 452ac5a) ([#168](https://github.com/woodleighschool/stemma/issues/168)) ([6f86395](https://github.com/woodleighschool/stemma/commit/6f863953b58d61e2b3009bdc2d52032ee576e771))
* **plugin:** lease the icon for every apply ([9f9fe1f](https://github.com/woodleighschool/stemma/commit/9f9fe1f05ebc467cf29afd6c9d6400fa7278509e))

## [0.11.0](https://github.com/woodleighschool/stemma/compare/v0.10.4...v0.11.0) (2026-10-11)


### ⚠ BREAKING CHANGES

* **plugin:** lease reconciliation content on demand
* **report:** use artifact versions or native metadata instead of destination.version.
* **lockfile:** reviewed source locks use the stemma.lock directory.
* **plugin:** reconciliation operations use interface version 2.
* **inspect:** resource operations use interface version 3.

### Features

* **cli:** group pipeline progress by phase ([b58d096](https://github.com/woodleighschool/stemma/commit/b58d096defdee4a1381e686249ad528a57bdda01))
* **icon:** select an application in the prepared installer ([b82ebc6](https://github.com/woodleighschool/stemma/commit/b82ebc629d8605afe537487bc5db6852344e7f0e))
* **inspect:** read files directly from artifacts ([4ee1dbe](https://github.com/woodleighschool/stemma/commit/4ee1dbe15db6069a493e87cd976888fbced4abb4))
* **inspect:** report application executable architectures ([9619302](https://github.com/woodleighschool/stemma/commit/96193028b982cdef66729073b7de4e6bf5d7afb7))
* **intune:** accept inspected subjects in included apps ([dea0ce1](https://github.com/woodleighschool/stemma/commit/dea0ce178db60b47b2f21d631c6a0674a546f06e))
* **jamf:** allow an explicit patch version ([531b5b3](https://github.com/woodleighschool/stemma/commit/531b5b32b45063a238a64ecef0de99b4840b532d))
* **lockfile:** store reviewed inputs by resource ([debdd81](https://github.com/woodleighschool/stemma/commit/debdd819cbe6124f116940466723f66c0f38fddd))
* **munki:** derive detection from inspected applications ([a519013](https://github.com/woodleighschool/stemma/commit/a5190131365f11649f34fb85d3a773f92b3dd060))
* **plugin:** lease reconciliation content on demand ([0f2b998](https://github.com/woodleighschool/stemma/commit/0f2b998b16313902599b3c08a391eef4d9cc258e))
* **plugin:** preview managed publication metadata ([5e52c82](https://github.com/woodleighschool/stemma/commit/5e52c82e4c7dbddbd7c03ff962129c949b2469d4))
* **plugin:** select package subjects by identifier ([a80d5dd](https://github.com/woodleighschool/stemma/commit/a80d5dddbfff9811b6c7539711c76273ca39dd6b))
* **software:** retain source version provenance ([4fd6d74](https://github.com/woodleighschool/stemma/commit/4fd6d745c839e0c8fcb8869bd3525ba5050198e7))
* **source:** authenticate GitHub lookups from the environment ([974a57f](https://github.com/woodleighschool/stemma/commit/974a57f40d13f3804b7b594d042afe464c0c8b0c))
* **source:** select the highest captured download version ([c2795b4](https://github.com/woodleighschool/stemma/commit/c2795b49417c709dc8c8fc7b67b564ccd3f0744b))
* **validate:** compare declarations with reviewed inputs ([9a6228c](https://github.com/woodleighschool/stemma/commit/9a6228c5b74f1fa6f4da5ea5a772b132d7c41f21))


### Bug Fixes

* **go:** update module github.com/modelcontextprotocol/go-sdk (218aedd → 944ac19) ([#164](https://github.com/woodleighschool/stemma/issues/164)) ([42628f5](https://github.com/woodleighschool/stemma/commit/42628f5f8c5c70c3cbfe9ce9c48afdc5b0bda5fd))
* **go:** update module github.com/modelcontextprotocol/go-sdk (3c08147 → 218aedd) ([#159](https://github.com/woodleighschool/stemma/issues/159)) ([c4327bf](https://github.com/woodleighschool/stemma/commit/c4327bf5d8568390e6dcbeff47aa8b46d74866d9))
* **go:** update module golang.org/x/image (v0.46.0 → v0.47.0) ([#152](https://github.com/woodleighschool/stemma/issues/152)) ([5bd1215](https://github.com/woodleighschool/stemma/commit/5bd1215c72bbb42820ee54184f3fa6b781b7be1c))
* **go:** update module golang.org/x/net (v0.60.0 → v0.61.0) ([#144](https://github.com/woodleighschool/stemma/issues/144)) ([176de2d](https://github.com/woodleighschool/stemma/commit/176de2df7bf741dd681040fc1ce05adc55fa18c0))
* **go:** update module golang.org/x/sync (v0.23.0 → v0.24.0) ([#148](https://github.com/woodleighschool/stemma/issues/148)) ([36fc2fc](https://github.com/woodleighschool/stemma/commit/36fc2fcbd583025f9ea83e4680b5101b432b3d8d))
* **go:** update module golang.org/x/term (v0.46.0 → v0.47.0) ([#153](https://github.com/woodleighschool/stemma/issues/153)) ([23ae862](https://github.com/woodleighschool/stemma/commit/23ae8627adb330d9791ebaeabea42d630b847414))
* **go:** update module golang.org/x/text (v0.42.0 → v0.43.0) ([#154](https://github.com/woodleighschool/stemma/issues/154)) ([ca304be](https://github.com/woodleighschool/stemma/commit/ca304be043182259dbaf43ec26909beec7bfb0ae))
* **intune:** derive publication previews before Graph translation ([f475760](https://github.com/woodleighschool/stemma/commit/f47576094c936475a66252cef125fa254dfd61b3))
* **jamf:** preview locally derived publication metadata ([7180a1c](https://github.com/woodleighschool/stemma/commit/7180a1c3c18e70db6b64ef7db92feaeb4e72337a))
* **report:** separate artifact and publication versions ([d64d544](https://github.com/woodleighschool/stemma/commit/d64d544bb7f9b8a865672d8ec408cab486f20f25))

## [0.10.4](https://github.com/woodleighschool/stemma/compare/v0.10.3...v0.10.4) (2026-10-10)


### Features

* **icon:** take artwork from a local application or file ([883adb3](https://github.com/woodleighschool/stemma/commit/883adb34bd642d4dd705bc1c773ee33b27bb8de7))


### Bug Fixes

* **go:** update module github.com/google/go-github/v92 (4dbe048 → 40091e2) ([#151](https://github.com/woodleighschool/stemma/issues/151)) ([d3379dc](https://github.com/woodleighschool/stemma/commit/d3379dce9df2a25750e893391b6a4ce27e8834c7))
* **go:** update module github.com/modelcontextprotocol/go-sdk (71fd646 → da6ad80) ([#146](https://github.com/woodleighschool/stemma/issues/146)) ([60d41b3](https://github.com/woodleighschool/stemma/commit/60d41b3150ec44c96145981d7800406cb41101c6))
* **go:** update module github.com/modelcontextprotocol/go-sdk (da6ad80 → 3c08147) ([#150](https://github.com/woodleighschool/stemma/issues/150)) ([3d5401f](https://github.com/woodleighschool/stemma/commit/3d5401f7e6678330f410ba55bf2d0a0189deaa9f))
* **treefs:** use current metadata during traversal ([3b7a096](https://github.com/woodleighschool/stemma/commit/3b7a09652c1e53f7e8ce22ddc85b8045e1460f2a))


### Performance Improvements

* **apple:** retain scoped handles while reading bundles ([871e92c](https://github.com/woodleighschool/stemma/commit/871e92c3fb5aeb0966517200025f14a62e286a52))
* **engine:** prepare applications from canonical tree leases ([f82b466](https://github.com/woodleighschool/stemma/commit/f82b466a7ac16502bfe983a7a7ad3e1224cdc103))
* **storage:** stream canonical trees through verified copies ([67ebd43](https://github.com/woodleighschool/stemma/commit/67ebd438074f3a5570e8f8b0b0821ecc87201981))

## [0.10.3](https://github.com/woodleighschool/stemma/compare/v0.10.2...v0.10.3) (2026-10-09)


### Bug Fixes

* **apple:** accept empty XAR contents without checksums ([f8ffb59](https://github.com/woodleighschool/stemma/commit/f8ffb5932d4b289084f737a896688f7058c65cf3))
* **apple:** verify frameworks with direct root links and several versions ([893c83e](https://github.com/woodleighschool/stemma/commit/893c83e491fc87b27142ebb9e0cdad555f4fef2f))
* **build:** unify Go toolchain and license tool versions ([9711802](https://github.com/woodleighschool/stemma/commit/9711802a1c611badff1051ff22caf9e154c46bc7))
* **go:** update module github.com/google/go-github/v92 (d61c874 → 4dbe048) ([#145](https://github.com/woodleighschool/stemma/issues/145)) ([275198a](https://github.com/woodleighschool/stemma/commit/275198ae74f3de9c98cbff0c790a03193e020ecb))
* **go:** update module github.com/modelcontextprotocol/go-sdk (8dd5d6a → 71fd646) ([#141](https://github.com/woodleighschool/stemma/issues/141)) ([a7c3639](https://github.com/woodleighschool/stemma/commit/a7c36393e581c70d1b5b3b460dee063c6a89e706))

## [0.10.2](https://github.com/woodleighschool/stemma/compare/v0.10.1...v0.10.2) (2026-10-08)


### Features

* **intune:** publish PKG install scripts ([9bcfde2](https://github.com/woodleighschool/stemma/commit/9bcfde294e8fee8488cec0ee9cbdb27cd140dfad))
* **macsoftware:** publish an application in a package ([ed7b29b](https://github.com/woodleighschool/stemma/commit/ed7b29b09562eac5c5c962055cc2cc0fd333b177))
* **reconcile:** group same-content lock refreshes ([32cd4e3](https://github.com/woodleighschool/stemma/commit/32cd4e3caff96961ee0c19a284209b961fc233ea))


### Bug Fixes

* **apple:** recognize unsigned generic bundle executables ([657ab00](https://github.com/woodleighschool/stemma/commit/657ab00316a0f273becb4d1c61571636ac59d8ea))
* **apple:** tolerate duplicate unselected payload entries ([3d76ad1](https://github.com/woodleighschool/stemma/commit/3d76ad1c05ae24eb79a0d07e11c84a7f927900af))
* **cli:** make progress and outcomes consistent ([875d723](https://github.com/woodleighschool/stemma/commit/875d7234a64ecc5ef3ed699def09448507a75084))
* **diskimage:** adopt upstream name and compression semantics ([950e9ea](https://github.com/woodleighschool/stemma/commit/950e9ea6c3609848063dcc89590a7fdeb7f2d199))
* **go:** update module github.com/azure/azure-sdk-for-go/sdk/azcore (v1.23.2 → v1.23.3) ([#128](https://github.com/woodleighschool/stemma/issues/128)) ([53443d1](https://github.com/woodleighschool/stemma/commit/53443d1a22d739074b79c2a6c30fe1063ecb0398))
* **go:** update module github.com/deploymenttheory/go-apfs-v2 (v0.17.2 → v0.18.0) ([#137](https://github.com/woodleighschool/stemma/issues/137)) ([684aa72](https://github.com/woodleighschool/stemma/commit/684aa7206feb35b77fee33663d3428bb0309f82a))
* **go:** update module github.com/google/go-github/v92 (2d16356 → b1a37cf) ([#132](https://github.com/woodleighschool/stemma/issues/132)) ([8ef7f32](https://github.com/woodleighschool/stemma/commit/8ef7f32315c18597dc89d3727d1e3373a85e2827))
* **go:** update module github.com/google/go-github/v92 (9962577 → 2d16356) ([#127](https://github.com/woodleighschool/stemma/issues/127)) ([5dff816](https://github.com/woodleighschool/stemma/commit/5dff816f98f480302803aed2ad18a7c7f2948f4e))
* **go:** update module github.com/google/go-github/v92 (b1a37cf → d61c874) ([#135](https://github.com/woodleighschool/stemma/issues/135)) ([65e181f](https://github.com/woodleighschool/stemma/commit/65e181f1e443737b41a378339061838d71ade1c3))
* **go:** update module github.com/mattn/go-runewidth (v0.0.30 → v0.0.31) ([#138](https://github.com/woodleighschool/stemma/issues/138)) ([cb648d9](https://github.com/woodleighschool/stemma/commit/cb648d9aa3d9a97e5085190a592a3f5dc5157240))
* **go:** update module github.com/microsoft/kiota-http-go (v1.5.6 → v1.5.7) ([#129](https://github.com/woodleighschool/stemma/issues/129)) ([46fd324](https://github.com/woodleighschool/stemma/commit/46fd3249cd4c22ebedf5d4afbdcf5daeb4416843))
* **go:** update module github.com/modelcontextprotocol/go-sdk (0f18bc7 → 172aebf) ([#123](https://github.com/woodleighschool/stemma/issues/123)) ([e18b113](https://github.com/woodleighschool/stemma/commit/e18b113131f18964d15496793af6cbedb8da997b))
* **go:** update module github.com/modelcontextprotocol/go-sdk (172aebf → 6737e73) ([#126](https://github.com/woodleighschool/stemma/issues/126)) ([8d3f74e](https://github.com/woodleighschool/stemma/commit/8d3f74e4a1a6b35371d9977ba3c4b7cdd3243dcd))
* **go:** update module github.com/modelcontextprotocol/go-sdk (6737e73 → 8dd5d6a) ([#131](https://github.com/woodleighschool/stemma/issues/131)) ([07b207b](https://github.com/woodleighschool/stemma/commit/07b207b194080abca2a3f83a55339f6353d141ae))
* **intune:** name the app whose type cannot change ([2e034d1](https://github.com/woodleighschool/stemma/commit/2e034d126c9860fc3c0ff29014b94059321b3f92))
* **macpkg:** include a payload in every package ([096f939](https://github.com/woodleighschool/stemma/commit/096f939853a19f495c5233dc70312c9f87d85e3b))
* **macsoftware:** avoid copying extracted packages twice ([82db508](https://github.com/woodleighschool/stemma/commit/82db5083ea13f0cb384de6aba7136c560d71bc09))
* **macsoftware:** default packages to receipt detection ([07e9e58](https://github.com/woodleighschool/stemma/commit/07e9e58dbfc0f0cb73d18336d877357e0c5e34e5))
* **macsoftware:** prepare nested disk images consistently ([5e7e613](https://github.com/woodleighschool/stemma/commit/5e7e613d4b021940b1ed4a97f2fc2b6df1cff2bd))
* **source:** allow HTTP mirrors for pinned Homebrew casks ([cd4990e](https://github.com/woodleighschool/stemma/commit/cd4990eec7e76a42a4448b4191dbcfb85f13f925))
* **source:** identify blocked redirect endpoints ([a45ce5e](https://github.com/woodleighschool/stemma/commit/a45ce5e3ba2566ccbb777d31c23e812990751411))

## [0.10.1](https://github.com/woodleighschool/stemma/compare/v0.10.0...v0.10.1) (2026-10-06)


### Features

* **cli:** recommend missing signature expectations ([67cbbde](https://github.com/woodleighschool/stemma/commit/67cbbdecd88af755e2bec6e320e03ada9446c2f6))
* select resources by profile ([edc641d](https://github.com/woodleighschool/stemma/commit/edc641d770f0c7e32bdce5aba07be9f7a607fd32))
* **signature:** cover the only signing subject and skip built packages ([ae9767e](https://github.com/woodleighschool/stemma/commit/ae9767ee845ae14bee6da40e24a05f4da01160bd))
* **signature:** recommend expectations for unverified inputs and setups ([6b8a8f8](https://github.com/woodleighschool/stemma/commit/6b8a8f861996456b632d9bf05dd971caaad23c2f))
* **signature:** verify Mac App Store signatures ([00a1433](https://github.com/woodleighschool/stemma/commit/00a14330b1bc6ed15017718d2abb48367d6e38ba))
* **signature:** warn when a Developer ID signature has no timestamp ([3350df2](https://github.com/woodleighschool/stemma/commit/3350df27924a9ca016d6410d28fb033ab2822e37))


### Bug Fixes

* **apple:** accept backslashes in sealed resource names ([d02b1d8](https://github.com/woodleighschool/stemma/commit/d02b1d8b158e30e5e7f91e275f54dc9668dd0c16))
* **engine:** retain invalid dependencies in changed runs ([baa17f5](https://github.com/woodleighschool/stemma/commit/baa17f58e67fafc497f465b599b64b029b9a4c94))
* **go:** update module github.com/modelcontextprotocol/go-sdk (c1ed348 → 0f18bc7) ([#121](https://github.com/woodleighschool/stemma/issues/121)) ([1b78ac5](https://github.com/woodleighschool/stemma/commit/1b78ac5078befd6d2907803b828489e8f20203de))

## [0.10.0](https://github.com/woodleighschool/stemma/compare/v0.9.1...v0.10.0) (2026-10-05)


### ⚠ BREAKING CHANGES

* **cli:** plugins list reads declarations; plugins inspect loads capabilities. JSON reports include unchanged outcomes independently of --all.

### Features

* **cli:** refine publication review output ([18d4ba9](https://github.com/woodleighschool/stemma/commit/18d4ba9cc1545454ea048b9a9c2ed83e41ce7b13))
* **cli:** separate activity from command results ([5a80ac8](https://github.com/woodleighschool/stemma/commit/5a80ac8366ab342937926d54329f9b81d220a7af))
* **plugins:** reuse cached installations ([51feb86](https://github.com/woodleighschool/stemma/commit/51feb86063471e71d82524c34f080173e6cea041))


### Bug Fixes

* **go:** update module github.com/deploymenttheory/go-apfs-v2 (v0.17.0 → v0.17.1) ([#94](https://github.com/woodleighschool/stemma/issues/94)) ([747a33f](https://github.com/woodleighschool/stemma/commit/747a33f2cdafbd2424a5f302351e968df3b48203))
* **go:** update module github.com/deploymenttheory/go-apfs-v2 (v0.17.1 → v0.17.2) ([#120](https://github.com/woodleighschool/stemma/issues/120)) ([2ca396d](https://github.com/woodleighschool/stemma/commit/2ca396d5478741d689aede7073613bfb75a76516))
* **go:** update module github.com/deploymenttheory/go-macos-pkg (v0.7.2 → v0.7.3) ([#108](https://github.com/woodleighschool/stemma/issues/108)) ([447ca6d](https://github.com/woodleighschool/stemma/commit/447ca6df36784526132c0ee14c1ec7a01e8d08fe))
* **go:** update module github.com/go-git/go-git/v6 (v6.0.0-alpha.5 → v6.0.0-beta.1) ([#115](https://github.com/woodleighschool/stemma/issues/115)) ([92bff47](https://github.com/woodleighschool/stemma/commit/92bff477a40a0635b59663ebf495677a57eb74d2))
* **go:** update module github.com/google/go-github/v92 (4a73e54 → 52908e2) ([#107](https://github.com/woodleighschool/stemma/issues/107)) ([48d2e2d](https://github.com/woodleighschool/stemma/commit/48d2e2d95a123d49bd1855bff64be4feb2f3b25c))
* **go:** update module github.com/google/go-github/v92 (52908e2 → 9962577) ([#118](https://github.com/woodleighschool/stemma/issues/118)) ([902d0d3](https://github.com/woodleighschool/stemma/commit/902d0d3b32c0982fa2eec71cf6ebfcce3536d62b))
* **go:** update module github.com/modelcontextprotocol/go-sdk (25a53e3 → b7d283d) ([#114](https://github.com/woodleighschool/stemma/issues/114)) ([efd239f](https://github.com/woodleighschool/stemma/commit/efd239fce818736ad05e9f0121050cea8db2eaf4))
* **go:** update module github.com/modelcontextprotocol/go-sdk (b7d283d → c1ed348) ([#116](https://github.com/woodleighschool/stemma/issues/116)) ([a088f3c](https://github.com/woodleighschool/stemma/commit/a088f3cd311d4f8ae5a53899f05b35a0e457c63a))
* **npm:** update dependency docusaurus-plugin-llms (0.6.0 → 0.6.1) ([#113](https://github.com/woodleighschool/stemma/issues/113)) ([b5d3204](https://github.com/woodleighschool/stemma/commit/b5d3204f8910ed1c0e6b1bbd624b3f7a99c5fdff))
* **source:** identify endpoints in HTTP failures ([98184d0](https://github.com/woodleighschool/stemma/commit/98184d07a9d79327eb8279896d10c384b82afa58))

## [0.9.1](https://github.com/woodleighschool/stemma/compare/v0.9.0...v0.9.1) (2026-10-03)


### Features

* extract icons from resource inputs ([bcb0939](https://github.com/woodleighschool/stemma/commit/bcb0939ce56095428c8fa82bb3c771ad3cfe7550))
* inspect resource inputs before building ([b36e7bd](https://github.com/woodleighschool/stemma/commit/b36e7bd4bac334b7401c2b092b08d70e921ca3c3))


### Bug Fixes

* decode native icon artwork across platforms ([1dd25fe](https://github.com/woodleighschool/stemma/commit/1dd25fec025a87547685984d897664464f6002c4))
* preserve artwork and report observed input changes ([a2bc1a5](https://github.com/woodleighschool/stemma/commit/a2bc1a5ac7e8009d77941c306cfda67b9abbe6a7))
* preserve inspection identity and icon outcomes ([ffacdc6](https://github.com/woodleighschool/stemma/commit/ffacdc60a6a3377006e94a1613f22795e5c6f6ed))
* read artwork through declared resource inputs ([0ba75d8](https://github.com/woodleighschool/stemma/commit/0ba75d821a8e5a09c34b0c1873df9bad677ed27f))

## [0.9.0](https://github.com/woodleighschool/stemma/compare/v0.8.2...v0.9.0) (2026-10-03)


### ⚠ BREAKING CHANGES

* unify source resolver contracts

### Features

* **cache:** maintain retained content automatically ([272921a](https://github.com/woodleighschool/stemma/commit/272921a39739fcbea83b714f7faacc4b7d295cc8))
* **go:** update module github.com/caarlos0/env/v11 (v11.3.1 → v11.4.1) ([#96](https://github.com/woodleighschool/stemma/issues/96)) ([80d4f20](https://github.com/woodleighschool/stemma/commit/80d4f2010a7336f055eb5d78361bb32ea2cc8ced))
* **go:** update module github.com/deploymenttheory/go-apfs-v2 (v0.13.0 → v0.15.1) ([#85](https://github.com/woodleighschool/stemma/issues/85)) ([f4ffcba](https://github.com/woodleighschool/stemma/commit/f4ffcbad1caaedfb98b923e45b1a8bc2929bd98b))
* **go:** update module github.com/deploymenttheory/go-apfs-v2 (v0.15.1 → v0.17.0) ([#97](https://github.com/woodleighschool/stemma/issues/97)) ([85ce03b](https://github.com/woodleighschool/stemma/commit/85ce03b037d7842f19757d60bf60c1581dd19cd0))
* **macpkg:** declare command links in package layouts ([a0b6ee5](https://github.com/woodleighschool/stemma/commit/a0b6ee5cda98bfbe569c39b6000eb072a1994e65))
* **npm:** update dependency oxlint (1.85.0 → 1.86.0) ([#74](https://github.com/woodleighschool/stemma/issues/74)) ([915c2d0](https://github.com/woodleighschool/stemma/commit/915c2d08349bf85a44f47991cd9921c68c9c27df))
* preserve archive metadata in application disk images ([2a47d06](https://github.com/woodleighschool/stemma/commit/2a47d06615714e51befffafbdac854d0d0c42647))
* **source:** expose resolved input versions and content roots ([cbfb60f](https://github.com/woodleighschool/stemma/commit/cbfb60f3d1c5448655318becd40bae171dc89f41))
* **source:** resolve Homebrew casks and standalone bottles ([ae7bc86](https://github.com/woodleighschool/stemma/commit/ae7bc8651c95c6f6cdcad2eb600521bc265c7005))
* **source:** resolve reviewed content from metadata ([862828c](https://github.com/woodleighschool/stemma/commit/862828c29067396e04ce9ad997197b99d854eb06))
* **source:** resolve WinGet installers from the community catalog ([1710154](https://github.com/woodleighschool/stemma/commit/1710154680b47223aa86204b72fd0e5dd9e3cec2))


### Bug Fixes

* **archive:** require archive suffixes for filename hints ([b01f21a](https://github.com/woodleighschool/stemma/commit/b01f21a9b3f9177e4984468f1b839f6f7e8a04a9))
* **build:** exclude MIT-0 sqlite module from license export ([7690f36](https://github.com/woodleighschool/stemma/commit/7690f36459d48ac8bc87c2eb0e39decf5c72b0c2))
* **contents:** recognize containers behind opaque download URLs ([129e15d](https://github.com/woodleighschool/stemma/commit/129e15d79c7a20f23102422473eee7ac9ee31185))
* **go:** update module github.com/azure/azure-sdk-for-go/sdk/storage/azblob (v1.8.1 → v1.8.2) ([#90](https://github.com/woodleighschool/stemma/issues/90)) ([cb1db6a](https://github.com/woodleighschool/stemma/commit/cb1db6a29bb0c5fb14aa16f8708c1e7d9c502c1e))
* **go:** update module github.com/go-git/go-billy/v6 (v6.0.0-alpha.2 → v6.0.0-beta.1) ([#101](https://github.com/woodleighschool/stemma/issues/101)) ([7f44466](https://github.com/woodleighschool/stemma/commit/7f4446658f6e23cae96988e9dd80b73bf663cbf5))
* **go:** update module github.com/google/go-github/v92 (48d0a66 → e741894) ([#89](https://github.com/woodleighschool/stemma/issues/89)) ([fc9e5a8](https://github.com/woodleighschool/stemma/commit/fc9e5a8c979fe8d887ee0654382d49f99c5dd985))
* **go:** update module github.com/google/go-github/v92 (93344bc → 9a9d77c) ([#95](https://github.com/woodleighschool/stemma/issues/95)) ([881042f](https://github.com/woodleighschool/stemma/commit/881042f252895059bf740a26adf211ff973366a6))
* **go:** update module github.com/google/go-github/v92 (9a9d77c → a3ddb8e) ([#102](https://github.com/woodleighschool/stemma/issues/102)) ([6799d55](https://github.com/woodleighschool/stemma/commit/6799d558bf23fd77abd64c9ee08899dc3a13d9c1))
* **go:** update module github.com/google/go-github/v92 (a3ddb8e → 4a73e54) ([#103](https://github.com/woodleighschool/stemma/issues/103)) ([f7948de](https://github.com/woodleighschool/stemma/commit/f7948deaec4fccbc780af0226404e7002d3a9c91))
* **go:** update module github.com/google/go-github/v92 (c674c93 → 93344bc) ([#92](https://github.com/woodleighschool/stemma/issues/92)) ([434d53a](https://github.com/woodleighschool/stemma/commit/434d53a55b1fff3c79a8ab639fce70a7913d73f4))
* **go:** update module github.com/google/go-github/v92 (e741894 → c674c93) ([#91](https://github.com/woodleighschool/stemma/issues/91)) ([0553446](https://github.com/woodleighschool/stemma/commit/0553446b10e467f58f58fe04c1e6e7a114ce71ea))
* **go:** update module github.com/modelcontextprotocol/go-sdk (1bfbc5c → 9ceba26) ([#80](https://github.com/woodleighschool/stemma/issues/80)) ([55fb900](https://github.com/woodleighschool/stemma/commit/55fb900c05e52b677c8b4884d04d2c016359413f))
* **go:** update module github.com/modelcontextprotocol/go-sdk (28ff432 → d04a013) ([#73](https://github.com/woodleighschool/stemma/issues/73)) ([52f8848](https://github.com/woodleighschool/stemma/commit/52f8848d196b962b55ccfdd9c5fc3cb6fd33c588))
* **go:** update module github.com/modelcontextprotocol/go-sdk (463c760 → 591c5fd) ([#70](https://github.com/woodleighschool/stemma/issues/70)) ([4811bd3](https://github.com/woodleighschool/stemma/commit/4811bd3ec5eb306dac09c074622cf9118cb67178))
* **go:** update module github.com/modelcontextprotocol/go-sdk (53effc0 → 25a53e3) ([#99](https://github.com/woodleighschool/stemma/issues/99)) ([c0075de](https://github.com/woodleighschool/stemma/commit/c0075de81f380f17609e638265135fa03223d24f))
* **go:** update module github.com/modelcontextprotocol/go-sdk (591c5fd → 28ff432) ([#72](https://github.com/woodleighschool/stemma/issues/72)) ([36f7c2f](https://github.com/woodleighschool/stemma/commit/36f7c2f5895c610daf1f77475931854314dc655f))
* **go:** update module github.com/modelcontextprotocol/go-sdk (9ceba26 → f4850f5) ([#86](https://github.com/woodleighschool/stemma/issues/86)) ([99d5873](https://github.com/woodleighschool/stemma/commit/99d5873efc9348171f1a6918dd8afc1ca4c836b8))
* **go:** update module github.com/modelcontextprotocol/go-sdk (bab4bf1 → e2ad683) ([#78](https://github.com/woodleighschool/stemma/issues/78)) ([c6c4da0](https://github.com/woodleighschool/stemma/commit/c6c4da0900b705f9f16e8b613c628701d601fab3))
* **go:** update module github.com/modelcontextprotocol/go-sdk (d04a013 → bab4bf1) ([#75](https://github.com/woodleighschool/stemma/issues/75)) ([7bfc6e6](https://github.com/woodleighschool/stemma/commit/7bfc6e669702c89ae1c7f4941f24377cb4717624))
* **go:** update module github.com/modelcontextprotocol/go-sdk (e2ad683 → 1bfbc5c) ([#79](https://github.com/woodleighschool/stemma/issues/79)) ([26c77f3](https://github.com/woodleighschool/stemma/commit/26c77f331b3d2e809187acd0f3b87a2f45a53fce))
* **go:** update module github.com/modelcontextprotocol/go-sdk (f4850f5 → 53effc0) ([#87](https://github.com/woodleighschool/stemma/issues/87)) ([df156db](https://github.com/woodleighschool/stemma/commit/df156dbb72047e2c661afbdfaf1283afb698a329))
* honor resolved filenames and application roots ([0bc3619](https://github.com/woodleighschool/stemma/commit/0bc36190cae6e99ee4138b171b7e5400adbcdcf9))
* **plugin:** version resolved content contracts ([c5f8f5d](https://github.com/woodleighschool/stemma/commit/c5f8f5d32a01009057420f539aea6e955d3f3720))
* **report:** distinguish resolved inputs from prepared resources ([cf2db42](https://github.com/woodleighschool/stemma/commit/cf2db42635cdf07452a58a4bfaad5cc8d2e0d57a))
* **source:** clarify registry selections and installer names ([90f3c37](https://github.com/woodleighschool/stemma/commit/90f3c370f70921031e5f5280a0ad5b1a898bf225))
* **source:** preserve discovery response semantics ([76c47ff](https://github.com/woodleighschool/stemma/commit/76c47ffddb5c2b6299c6b1a62ddbc25dbbdeed7d))


### Performance Improvements

* **source:** share and revalidate discovery responses ([5b8556e](https://github.com/woodleighschool/stemma/commit/5b8556e5afe2e150e4e6080c88d71ef65b28f9c2))


### Code Refactoring

* unify source resolver contracts ([4a9ac8b](https://github.com/woodleighschool/stemma/commit/4a9ac8bcf0924665296b49209177d9e83f1b0807))


### Tests

* **diskimage:** adapt native symlink targets at fixture boundary ([e526343](https://github.com/woodleighschool/stemma/commit/e526343e3f81e96fd4715508d10fac2af302f83c))
* establish runner-owned HTTPS trust ([74f01f0](https://github.com/woodleighschool/stemma/commit/74f01f02c6766e3e8ab94314d21210b47fe44f21))
* **source:** open WinGet fixtures with native SQLite paths ([c5a1747](https://github.com/woodleighschool/stemma/commit/c5a1747b744329e2e42cf8db85447558c9933392))


### Continuous Integration

* run Linux tests on Ubuntu 26.04 ([cbd5a1d](https://github.com/woodleighschool/stemma/commit/cbd5a1d6c211f590e6be69fa285d0303f2c49d11))
* start renovate and release please runs in .github ([43627b7](https://github.com/woodleighschool/stemma/commit/43627b7c613bcc1ac7385416dfed1ca36eab52d1))


### Miscellaneous Chores

* **mise:** lock file maintenance tool (mise) ([#81](https://github.com/woodleighschool/stemma/issues/81)) ([59ba316](https://github.com/woodleighschool/stemma/commit/59ba316f6629a85da8bc92a58c11981d1e707fcb))
* **mise:** lock file maintenance tool (mise) ([#83](https://github.com/woodleighschool/stemma/issues/83)) ([0a98918](https://github.com/woodleighschool/stemma/commit/0a98918caeb4e37bc75071d465b5e3d0b6cdd7c5))
* **mise:** update tool lefthook (2.1.14 → 2.1.15) ([#100](https://github.com/woodleighschool/stemma/issues/100)) ([21f4249](https://github.com/woodleighschool/stemma/commit/21f4249d597945584550196955cfd3e6cb7573a4))
* **mise:** update tool oxfmt (0.70.0 → 0.71.0) ([#88](https://github.com/woodleighschool/stemma/issues/88)) ([4309001](https://github.com/woodleighschool/stemma/commit/4309001903735e6422f9e3a9c3044d6dfc8898e5))
* **npm:** lock file maintenance dependency (npm) ([#82](https://github.com/woodleighschool/stemma/issues/82)) ([5171eb5](https://github.com/woodleighschool/stemma/commit/5171eb55782dc37b0737c5b89181f0ab92d2e7d3))
* **npm:** lock file maintenance dependency (npm) ([#84](https://github.com/woodleighschool/stemma/issues/84)) ([12cf5f6](https://github.com/woodleighschool/stemma/commit/12cf5f6e4bac3bbeb0c83b37529d9925efa864f4))
* **npm:** lock file maintenance dependency (npm) ([#98](https://github.com/woodleighschool/stemma/issues/98)) ([2885fd7](https://github.com/woodleighschool/stemma/commit/2885fd7b1f66d1e55c436f537bde48953d013bfd))
* **npm:** update dependency pnpm (12.6.0 → 12.8.0) ([#76](https://github.com/woodleighschool/stemma/issues/76)) ([80e1fb9](https://github.com/woodleighschool/stemma/commit/80e1fb9e1186757c9636d14281a0689ba6006570))
* **npm:** update dependency pnpm (12.8.0 → 12.8.1) ([#77](https://github.com/woodleighschool/stemma/issues/77)) ([ea0ac25](https://github.com/woodleighschool/stemma/commit/ea0ac2523cc1445280f1386835e470e90e50bc39))

## [0.8.2](https://github.com/woodleighschool/stemma/compare/v0.8.1...v0.8.2) (2026-09-29)


### Features

* **apple:** accept nested code under Developer ID requirements ([737d54b](https://github.com/woodleighschool/stemma/commit/737d54bd50df6ad0d4086a9a5feac7cfa3fedcd2))
* **apple:** verify xattr signatures and reject lossy copies ([beb0bbf](https://github.com/woodleighschool/stemma/commit/beb0bbf39d27c6373f5fe18739a6f09dad327dcc))
* **intune:** detect Mac apps by the selected application ([3c10aaf](https://github.com/woodleighschool/stemma/commit/3c10aaf4c38c0a8d5b953ab192b915d834db4d29))
* **source:** select GitHub releases by tag pattern ([7781209](https://github.com/woodleighschool/stemma/commit/7781209fe0cb03cc4c285114205e7bd4fd7ecb7b))


### Bug Fixes

* enable windows arm64 releases ([7e92a41](https://github.com/woodleighschool/stemma/commit/7e92a41e0eb965fc1cbee433301e6f42cddd9de0))
* **go:** update module github.com/azure/azure-sdk-for-go/sdk/azcore (v1.23.1 → v1.23.2) ([#67](https://github.com/woodleighschool/stemma/issues/67)) ([a214c8e](https://github.com/woodleighschool/stemma/commit/a214c8ee56de39839f4d33b350c4a28cb87f0ccc))
* **go:** update module github.com/modelcontextprotocol/go-sdk (7cb505c → 463c760) ([#66](https://github.com/woodleighschool/stemma/issues/66)) ([b46306f](https://github.com/woodleighschool/stemma/commit/b46306fd29483706d0de3ab0bf63a25f1ce28916))
* **go:** update module github.com/pb33f/ordered-map/v2 (v2.3.1 → v2.3.2) ([#65](https://github.com/woodleighschool/stemma/issues/65)) ([f5c44b5](https://github.com/woodleighschool/stemma/commit/f5c44b52cd74cc398eee0e5991d23af8c63b5cb4))
* **source:** use upstream GitHub credential isolation ([33e775a](https://github.com/woodleighschool/stemma/commit/33e775a2bc8b4b8e97535369a4ed6a0399ed3a6d))


### Code Refactoring

* **cli:** construct commands separately ([c7c3ccf](https://github.com/woodleighschool/stemma/commit/c7c3ccf8822be8c9de733879bc689b5096751f47))
* **destinations:** separate metadata and publication steps ([e7c2656](https://github.com/woodleighschool/stemma/commit/e7c2656426ed41113c12c74c40009ca24c9ade01))
* **engine:** give each run its execution state ([ac5da9b](https://github.com/woodleighschool/stemma/commit/ac5da9bf50856cfdf251f46f4975cb586350baea))
* **reconcile:** use GitHub clients and separate proposals ([cebc88d](https://github.com/woodleighschool/stemma/commit/cebc88d0a4c22627d9823e68b2d3b6bc6550b61b))
* **source:** separate lock entries from acquisition ([6010de4](https://github.com/woodleighschool/stemma/commit/6010de4ef2df04799e72e8dfa845ff4270a93ef1))
* trim inspection and packaging entry points ([083fc82](https://github.com/woodleighschool/stemma/commit/083fc828a4d7246b3ad04d9f8a66cc95a136e774))

## [0.8.1](https://github.com/woodleighschool/stemma/compare/v0.8.0...v0.8.1) (2026-09-28)


### Features

* **intune:** manage app categories ([33018b0](https://github.com/woodleighschool/stemma/commit/33018b028f10152dd225463aeabce6cf352db013))


### Bug Fixes

* **go:** update module github.com/modelcontextprotocol/go-sdk (a1b0a98 → 7cb505c) ([#63](https://github.com/woodleighschool/stemma/issues/63)) ([0b7b923](https://github.com/woodleighschool/stemma/commit/0b7b9231e7b5c982b198e0d42aed7bf422136c3e))
* **intune:** publish the first upload of a new app ([eacdefe](https://github.com/woodleighschool/stemma/commit/eacdefe031d10b7b4397b8746a854e1c95e89b0a))


### Documentation

* refine README overview ([945a870](https://github.com/woodleighschool/stemma/commit/945a870a1a09015a0662361ea59cbb11f25fc9be))


### Miscellaneous Chores

* **intune:** regenerate the Graph client from msgraph-metadata b8cbef9 ([c45bae9](https://github.com/woodleighschool/stemma/commit/c45bae9e413724fff95113a96c63b27457a670a6))

## [0.8.0](https://github.com/woodleighschool/stemma/compare/v0.7.1...v0.8.0) (2026-09-28)


### ⚠ BREAKING CHANGES

* **jamf:** manage software install and patch policies

### Features

* **config:** accept YAML anchors and aliases ([9ebd8a0](https://github.com/woodleighschool/stemma/commit/9ebd8a0d0ff82051ca38b5edf2bdc0a6dc85f6e9))
* **jamf:** manage software install and patch policies ([9cff8af](https://github.com/woodleighschool/stemma/commit/9cff8af4b3a139b4710b69da9d323b3dfe72cb15))


### Bug Fixes

* **go:** update module github.com/modelcontextprotocol/go-sdk (e07f0c9 → a1b0a98) ([#61](https://github.com/woodleighschool/stemma/issues/61)) ([520dafc](https://github.com/woodleighschool/stemma/commit/520dafcdd893b163816f3ae4880200edce8e5eb8))
* **jamf:** use merge patches for title updates ([c8b3624](https://github.com/woodleighschool/stemma/commit/c8b36248debc3f42dd2d23cafe6c3f4d33b0500a))
* **reconcile:** acquire locked inputs and plan proposals once ([8df3773](https://github.com/woodleighschool/stemma/commit/8df3773c7b90b45eb91a9363f5c79fa5ad1d6b06))


### Documentation

* document Jamf and Intune permissions ([c50ae16](https://github.com/woodleighschool/stemma/commit/c50ae165f4d59b0f0460bf2f0fca88b36c90e99d))


### Miscellaneous Chores

* **mise:** update tool golangci-lint (2.13.2 → 2.14.0) ([#54](https://github.com/woodleighschool/stemma/issues/54)) ([a0eae13](https://github.com/woodleighschool/stemma/commit/a0eae130d56086b940110aad5fbc8ece9078dbec))

## [0.7.1](https://github.com/woodleighschool/stemma/compare/v0.7.0...v0.7.1) (2026-09-28)


### Bug Fixes

* **intune:** report minimum OS as a single version ([a49e9c3](https://github.com/woodleighschool/stemma/commit/a49e9c3b0184ecc097a4b76e2abf38708ee5c105))

## [0.7.0](https://github.com/woodleighschool/stemma/compare/v0.6.0...v0.7.0) (2026-09-28)


### ⚠ BREAKING CHANGES

* **intune:** remove unsupported content retention

### Features

* **intune:** remove unsupported content retention ([cbf8e19](https://github.com/woodleighschool/stemma/commit/cbf8e19f5f9d030714aad0d0290fe73ffdf9a8f1))


### Bug Fixes

* **intune:** resume content publication ([8cae52d](https://github.com/woodleighschool/stemma/commit/8cae52d3fd4b1c52cc073e14de34a6bad5592609))
* **munki:** truncate installer sizes to whole KiB ([0de624a](https://github.com/woodleighschool/stemma/commit/0de624aa2763b2073da958c9a1887094fe67eed9))


### Continuous Integration

* prefix release tags for Go module consumers ([6f986a8](https://github.com/woodleighschool/stemma/commit/6f986a89e0ec97f298d7cbe416bb8e4feceb066c))
* skip checks for generated release commits ([e4466b0](https://github.com/woodleighschool/stemma/commit/e4466b041c0fa04ad863694495cb5ed1222eed6e))

## [0.6.0](https://github.com/woodleighschool/stemma/compare/v0.5.0...v0.6.0) (2026-09-28)


### ⚠ BREAKING CHANGES

* compare preparation across plugin versions

### Features

* compare preparation across plugin versions ([462ae74](https://github.com/woodleighschool/stemma/commit/462ae740f942f0b20033a4dca31f4baff9f31099))
* declare disk image and package compression ([cdd58b7](https://github.com/woodleighschool/stemma/commit/cdd58b7beca3650b53bb78de968f192f45b53bbd))
* **go:** update module github.com/deploymenttheory/go-apfs-v2 (v0.11.3 → v0.13.0) ([#57](https://github.com/woodleighschool/stemma/issues/57)) ([a447d59](https://github.com/woodleighschool/stemma/commit/a447d59b2adb9316fd8a88e6a3a2466663b9e05c))


### Bug Fixes

* allow absent bundle executable declarations ([08f7fed](https://github.com/woodleighschool/stemma/commit/08f7fed32515a7bb5147fe73c23941a2d7f267e1))
* **go:** update module github.com/deploymenttheory/go-apfs-v2 (v0.11.2 → v0.11.3) ([#31](https://github.com/woodleighschool/stemma/issues/31)) ([a9934e5](https://github.com/woodleighschool/stemma/commit/a9934e51b095c2063a513886057ca1af8a3bd006))
* **go:** update module github.com/deploymenttheory/go-bindings-macosplatform (v0.20.1-0.20260927034632-71544a14f48a → v0.20.1) ([#56](https://github.com/woodleighschool/stemma/issues/56)) ([66a52ad](https://github.com/woodleighschool/stemma/commit/66a52ad80f75ec60a565665741beaef7ad703126))


### Performance Improvements

* **apple:** decode PBZX payloads with up to eight workers ([a387cff](https://github.com/woodleighschool/stemma/commit/a387cffe7b761c9e76203bbe8dad53be4a6c9ab0))
* **pkgbuild:** compress payloads with klauspost gzip ([ab7694b](https://github.com/woodleighschool/stemma/commit/ab7694b0c8aba045a61bce4e358aead6d2c0c9f6))


### Documentation

* reorganize guides and refresh catalog documentation ([225888a](https://github.com/woodleighschool/stemma/commit/225888a30e3012d5d2f4e7469c6679f95a99329c))


### Miscellaneous Chores

* align formatter ignores and rebuild tool locks ([d11def5](https://github.com/woodleighschool/stemma/commit/d11def59e5de3a672b7702fe494a61ca7547f74f))
* include dependency licenses in release artifacts ([d6b6c84](https://github.com/woodleighschool/stemma/commit/d6b6c84ec3bc887af12e56c92938f4db63dd8fd8))
* remove release version bootstrap overrides ([927385a](https://github.com/woodleighschool/stemma/commit/927385a5e4b09d6673e7dba023fd5d3965d19922))
* tidy modules directly in GoReleaser ([77e4ce7](https://github.com/woodleighschool/stemma/commit/77e4ce745672c5aa42e66c69d3b3a07f6433ad88))

## [0.5.0](https://github.com/woodleighschool/stemma/compare/v0.4.0...v0.5.0) (2026-09-27)


### ⚠ BREAKING CHANGES

* declare signing expectations per subject

### Features

* declare signing expectations per subject ([b3ba758](https://github.com/woodleighschool/stemma/commit/b3ba758fdf00bb0e59df200eb72ad380238f240e))


### Build System

* **deps:** use upstream macOS platform bindings ([0e2798f](https://github.com/woodleighschool/stemma/commit/0e2798fab42562a3014c536bb9854bef61f83266))

## [0.4.0](https://github.com/woodleighschool/stemma/compare/v0.3.0...v0.4.0) (2026-09-27)


### ⚠ BREAKING CHANGES

* **plugin:** version operations and publish portable bundles
* record input locks in update and compare catalog changes
* evaluate settings only where commands use them
* **windows:** prepare setup directories and derive Intune apps
* **cli:** stream preparation progress and artifact reports
* **source:** separate fetch state from reviewed inputs

### Features

* **cli:** stream preparation progress and artifact reports ([d6ddf1c](https://github.com/woodleighschool/stemma/commit/d6ddf1c97608f6e5d542dc186985e7729a268d90))
* evaluate settings only where commands use them ([412ba59](https://github.com/woodleighschool/stemma/commit/412ba596ccaca681468c65184bf7bf137cfbad1f))
* **go:** update module github.com/deploymenttheory/go-apfs-v2 (v0.10.0 → v0.11.2) ([#50](https://github.com/woodleighschool/stemma/issues/50)) ([4aaff3b](https://github.com/woodleighschool/stemma/commit/4aaff3badfe5313d544391828e1b973a2e310e9e))
* **macpkg:** verify wrapped installer signatures ([3f5f158](https://github.com/woodleighschool/stemma/commit/3f5f1583089f2463801e578669f535965b6e1a46))
* **mcp:** expose catalog discovery and preparation tools ([f029a47](https://github.com/woodleighschool/stemma/commit/f029a477be924802ff5688963d2d9f4f5575a4d0))
* **plugin:** version operations and publish portable bundles ([a833986](https://github.com/woodleighschool/stemma/commit/a833986f109d411ff350bf3be3b98ceab2705b97))
* record input locks in update and compare catalog changes ([1a8db25](https://github.com/woodleighschool/stemma/commit/1a8db254d1bac9f1ab7c95d33361fc29d5c4a6f5))
* **source:** separate fetch state from reviewed inputs ([40709bc](https://github.com/woodleighschool/stemma/commit/40709bcba9ceaeb6156a3dbd60542675f4839786))
* **windows:** prepare setup directories and derive Intune apps ([58567bf](https://github.com/woodleighschool/stemma/commit/58567bfbeb8a8f3e8bd37cc2e2cbc2a8bba94985))


### Bug Fixes

* **mac:** inspect applets and render native icons ([cd34f7a](https://github.com/woodleighschool/stemma/commit/cd34f7a1e9b7fabfb0b18916b84fb9948c4f8765))


### Miscellaneous Chores

* **deps:** drop the lzfse fork replace ([dc41e5c](https://github.com/woodleighschool/stemma/commit/dc41e5cbe49dcbebe5e123c8677b7d76bd8ecbf8))

## [0.3.0](https://github.com/woodleighschool/stemma/compare/v0.2.1...v0.3.0) (2026-09-26)


### ⚠ BREAKING CHANGES

* **source:** parse download links from HTML attributes
* **jamf:** resolve deployment objects by name
* **intune:** use semantic metadata and support Mac LOB apps
* derive destination metadata from prepared software
* derive plugin contracts from typed configs
* use canonical publication references
* reconcile destinations without local state
* flatten source resolver inputs
* preparation no longer produces icons and `--refresh-icons`, the `refresh_icons` request field and resource `cache_variants` are removed. Declare `spec.icon` and commit the file `stemma icon` renders.
* verify publisher signatures with one signature policy

### Features

* **actions:** add publish-plugin ([dd61b5a](https://github.com/woodleighschool/stemma/commit/dd61b5aaac7a9d97f6eb9b3f0848ae67818a4ffb))
* add stemma reconcile ([4134135](https://github.com/woodleighschool/stemma/commit/41341355c91626178109d85a2f4bd2ee3862617d))
* **apple:** extract an application bundle from a package payload ([c9f9ef6](https://github.com/woodleighschool/stemma/commit/c9f9ef6abaed8792a686f78891ee6480d004cc91))
* **cli:** print text reports with optional JSON ([1d7f04e](https://github.com/woodleighschool/stemma/commit/1d7f04e08860123f96b7188a19ad42c0deb146f6))
* compose package contents and evaluate typed expressions ([42bfb71](https://github.com/woodleighschool/stemma/commit/42bfb7145b70156520e7627768094878d265c399))
* derive and refresh MacSoftware icons automatically ([d7ca830](https://github.com/woodleighschool/stemma/commit/d7ca830f455be35fec185b6b3fbc3c1293155393))
* derive destination metadata from prepared software ([80ca318](https://github.com/woodleighschool/stemma/commit/80ca318417ac1d759352f4f72a3d99a683a5e605))
* derive Munki pkginfo defaults like makepkginfo ([51175eb](https://github.com/woodleighschool/stemma/commit/51175eb32cbf4a5189e43501b37f2cedc13eefcf))
* derive signers with stemma signature ([0c7168d](https://github.com/woodleighschool/stemma/commit/0c7168dff08f164bb8d6475fbf59a870a4dea176))
* **engine:** expose candidate resolution and lock helpers ([9121a3d](https://github.com/woodleighschool/stemma/commit/9121a3dad234c4bbdb8e228f1444db7080c83c34))
* **engine:** leave software outside the run to its destination ([5be1d3d](https://github.com/woodleighschool/stemma/commit/5be1d3d4a980e3bca2f0cfe89feb93d159010c87))
* inspect bundles and extract icons across platforms ([22301b9](https://github.com/woodleighschool/stemma/commit/22301b9a6bb343708583dc304c88d446e6c16499))
* **intune:** use semantic metadata and support Mac LOB apps ([88fc704](https://github.com/woodleighschool/stemma/commit/88fc704413d56788a3837c4a5aeff786a49ca4e7))
* **jamf:** resolve deployment objects by name ([d7da826](https://github.com/woodleighschool/stemma/commit/d7da8262468b812e27256801bdaeb250c90d99f9))
* **macpkg:** expose input facts to package expressions ([cbc1483](https://github.com/woodleighschool/stemma/commit/cbc148347529178395f049686d2ec0ba54f8ddcc))
* **macsoftware:** build disk images from application archives ([3929992](https://github.com/woodleighschool/stemma/commit/39299927012073852560ad069dd620a9e2f078f3))
* **macsoftware:** inspect and verify installer inventories ([3505b97](https://github.com/woodleighschool/stemma/commit/3505b97548b110d537d83f29420bbbbb12f7be4b))
* **npm:** update dependency oxlint (1.82.0 → 1.83.0) ([#21](https://github.com/woodleighschool/stemma/issues/21)) ([922da39](https://github.com/woodleighschool/stemma/commit/922da39f4bef5a8c549a7779004407a3e2838617))
* **npm:** update dependency oxlint (1.83.0 → 1.84.0) ([#35](https://github.com/woodleighschool/stemma/issues/35)) ([ae1c59a](https://github.com/woodleighschool/stemma/commit/ae1c59a8c5cee9c91d8a8fd3870528ede513cbf5))
* **npm:** update dependency oxlint (1.84.0 → 1.85.0) ([#36](https://github.com/woodleighschool/stemma/issues/36)) ([109b815](https://github.com/woodleighschool/stemma/commit/109b81546059b4f2185c4f04b03dcd16f8dfd86f))
* **plugins:** publish GoReleaser releases as OCI plugins ([9aa8d17](https://github.com/woodleighschool/stemma/commit/9aa8d1783e47ba62f8f67edf51c585b983f42b0c))
* publish committed icons and render them with stemma icon ([28f32ef](https://github.com/woodleighschool/stemma/commit/28f32efe11f19bef2572b855acf5e3a83996655f))
* **reconcile:** confirm pending proposals without downloading them again ([4570b3d](https://github.com/woodleighschool/stemma/commit/4570b3d08c91d915bcf1393ae2f97bf620854700))
* **reconcile:** leave suspended resources out of proposals ([2f47d64](https://github.com/woodleighschool/stemma/commit/2f47d646c23eb87f77272591aede20e133e6150e))
* **reconcile:** reconcile Git-backed projects through configured source control ([934f0ef](https://github.com/woodleighschool/stemma/commit/934f0efc6962f492a26450e5e03c77b57ad4ac8c))
* record static PKG installer declarations ([4b755f7](https://github.com/woodleighschool/stemma/commit/4b755f798cb40038b7edd7f42b1394116f9d96a8))
* **source:** accept absolute file input paths ([b86b3f8](https://github.com/woodleighschool/stemma/commit/b86b3f8981fdf61e3fd0de9a74ff81537e2bb5a4))
* **source:** include GitHub prereleases ([1f620ff](https://github.com/woodleighschool/stemma/commit/1f620ff7a7e0604910f3358cd1a6ec0fab099a1d))
* **source:** parse download links from HTML attributes ([5a8ee0e](https://github.com/woodleighschool/stemma/commit/5a8ee0efb7ffb5606265399c89bb50074c3f6cbd))
* **source:** refresh remote inputs efficiently ([ba2a0e6](https://github.com/woodleighschool/stemma/commit/ba2a0e68f8099864d7ecff7a6f58f3eb4602091e))
* **source:** resolve relative HTTP download links ([ba6b62f](https://github.com/woodleighschool/stemma/commit/ba6b62fad941bcf43b2073974a9a0510722bce09))
* suspend resources from runs without selectors ([929123d](https://github.com/woodleighschool/stemma/commit/929123d12cac223970f200f4a771bf929eca86cc))
* verify publisher signatures with one signature policy ([145554a](https://github.com/woodleighschool/stemma/commit/145554a2f1382fb7c8e53849a3e28d2b44f1d737))


### Bug Fixes

* **apple:** report cancellation when payload reads are interrupted ([61952bd](https://github.com/woodleighschool/stemma/commit/61952bdc04fbad6c54b1c0581f76025d1dd66d0e))
* **archive:** carry POSIX names through trees and images ([bc27771](https://github.com/woodleighschool/stemma/commit/bc27771f8f337862081093df4ec72a401f0d4ad8))
* **archive:** normalize symlink permissions ([677f00f](https://github.com/woodleighschool/stemma/commit/677f00fae1fa9db0539c6f7094469add56ef1c17))
* bubbletea bug ([aa4b726](https://github.com/woodleighschool/stemma/commit/aa4b726af1895010ef4e2c37082a9d2a8d9d6af1))
* **deps:** pin lzfse to a fork that reads short literal payloads ([b9d878a](https://github.com/woodleighschool/stemma/commit/b9d878a12241c5fe5a50e78d13c8bc0610f0d394))
* **deps:** pin package signature verification ([021a6bc](https://github.com/woodleighschool/stemma/commit/021a6bca215518691d887ad4989e712c4661cc49))
* **deps:** read compressed disk image chunks once ([8b69848](https://github.com/woodleighschool/stemma/commit/8b698487b097a9f11db5209269a6272d329830b6))
* **deps:** update go-apfs-v2 to v0.10.0 ([a490c2c](https://github.com/woodleighschool/stemma/commit/a490c2c44ffdd513e943abcc1180ac0b97265cbd))
* **deps:** use released go-macos-pkg v0.7.1 ([00a6484](https://github.com/woodleighschool/stemma/commit/00a6484bebac12f79b875280225547234db4e420))
* **diskimage:** separate logical capacity from read limits ([f8f58c2](https://github.com/woodleighschool/stemma/commit/f8f58c2c3079750cb191bf814760fd678f8d4d12))
* **engine:** isolate resource failures ([3d76b46](https://github.com/woodleighschool/stemma/commit/3d76b46f15ce560774b1dad072dd6f4286c637a7))
* **engine:** scope resource evaluation to the selected closure ([bec58c2](https://github.com/woodleighschool/stemma/commit/bec58c21973c9cac344aab6439afeacc963c1879))
* **go:** update module charm.land/bubbletea/v2 (v2.0.9 → v2.0.10) ([#41](https://github.com/woodleighschool/stemma/issues/41)) ([69b7ba7](https://github.com/woodleighschool/stemma/commit/69b7ba7a6ef976ae50c50ba72b29ffd38b304684))
* **go:** update module github.com/bmatcuk/doublestar/v4 (v4.10.0 → v4.10.2) ([#30](https://github.com/woodleighschool/stemma/issues/30)) ([ed50dfd](https://github.com/woodleighschool/stemma/commit/ed50dfd90408f3088147a0c626a37d109fee1c49))
* **go:** update module github.com/deploymenttheory/go-macos-pkg (v0.7.2-0.20260924122851-a012bc692bc4 → v0.7.2) ([#44](https://github.com/woodleighschool/stemma/issues/44)) ([0245c3e](https://github.com/woodleighschool/stemma/commit/0245c3ed59a304c08255b1628e0d5f171a2793e3))
* **go:** update module github.com/ebitengine/purego (v0.11.0 → v0.11.1) ([#34](https://github.com/woodleighschool/stemma/issues/34)) ([c68f72c](https://github.com/woodleighschool/stemma/commit/c68f72ca01d922a51ce27516dca373b89e08b04c))
* **go:** update module github.com/klauspost/compress (v1.20.0 → v1.20.1) ([#46](https://github.com/woodleighschool/stemma/issues/46)) ([81a8b66](https://github.com/woodleighschool/stemma/commit/81a8b663ebb28c32466d42d086f2c2224352a78f))
* **go:** update module github.com/microsoft/kiota-abstractions-go (v1.11.0 → v1.11.1) ([#24](https://github.com/woodleighschool/stemma/issues/24)) ([0901c4a](https://github.com/woodleighschool/stemma/commit/0901c4ac2d355852ae429ab17453742fb51ef059))
* keep resource work in one progress tree ([a8e870b](https://github.com/woodleighschool/stemma/commit/a8e870b4fee561af9874379a3efe55ff0b85da53))
* **macsoftware:** allow packages with multiple applications ([308b6cc](https://github.com/woodleighschool/stemma/commit/308b6cc02f2a0ef092e966822f23c8051fb1757b))
* **plugin:** keep integer and duration types in forwarded logs ([388637f](https://github.com/woodleighschool/stemma/commit/388637f436f79e47b2ff26cb3aedce79b1a3c5af))
* preserve icon artwork with minimal bundle extraction ([5767907](https://github.com/woodleighschool/stemma/commit/5767907aedfac5799255e62e7dc0f091faba9c21))
* preserve resolver evidence through source locks ([9491f0a](https://github.com/woodleighschool/stemma/commit/9491f0ab41fdd8740c3e1057c2a3d9d1d98df4e8))
* resolve GitHub assets with unambiguous globs ([ca0cf6e](https://github.com/woodleighschool/stemma/commit/ca0cf6e0c3d396cfb53681c6f15e5555e0c4a1e1))
* respect Windows filesystem semantics ([92d1cee](https://github.com/woodleighschool/stemma/commit/92d1cee3daa4badd68a1154f4148e3fab568081f))
* show nested stages on their operation row ([bbd7182](https://github.com/woodleighschool/stemma/commit/bbd71824457ffefbc3fc0b2ef5558cd9c852b569))


### Performance Improvements

* read DMGs lazily and streamline app verification ([dbf714c](https://github.com/woodleighschool/stemma/commit/dbf714c46ad4be30f7f562ee03713d404a7bd5ee))
* stream verified PKG payloads without a pipe ([323998a](https://github.com/woodleighschool/stemma/commit/323998a387984e4af8f9311550773f8064858798))
* use concurrent package readers from fork ([16800d4](https://github.com/woodleighschool/stemma/commit/16800d4c93f3e5fc1f19f001c2e1e3432ea84865))
* verify apps without hashing the whole bundle ([bc63065](https://github.com/woodleighschool/stemma/commit/bc6306599540ddbcf0968114646accb452d68372))


### Code Refactoring

* derive plugin contracts from typed configs ([19204a5](https://github.com/woodleighschool/stemma/commit/19204a5000b92a982cf62b37eb0614ed55e14987))
* finish stages on their progress row ([8aa4ce6](https://github.com/woodleighschool/stemma/commit/8aa4ce631c2e562b7759ccea7af9a390e03181d4))
* flatten source resolver inputs ([fa762be](https://github.com/woodleighschool/stemma/commit/fa762be056fa7d983f099fedff63d1a1d3d0f504))
* keep packaging inputs portable ([aa2cc7a](https://github.com/woodleighschool/stemma/commit/aa2cc7acf74243c594a01bed96723e96171d5166))
* **plugins:** move to oras-go v3 ([7986ab4](https://github.com/woodleighschool/stemma/commit/7986ab4920514a9693791d1af2546f513b9cdc4e))
* reconcile destinations without local state ([5c2cc6a](https://github.com/woodleighschool/stemma/commit/5c2cc6a2d25ff97c6b75fb4ee9efb0bc52f4a749))
* share package and project test fixtures ([2adbaf6](https://github.com/woodleighschool/stemma/commit/2adbaf6111c5a1a4a55606f4e7b63c4622064814))
* use canonical publication references ([71ee3ca](https://github.com/woodleighschool/stemma/commit/71ee3ca0da1dc6a4421d0fd94a1aef8d3b5efe02))


### Tests

* use a Windows-valid icon filename ([2b7c1cf](https://github.com/woodleighschool/stemma/commit/2b7c1cf87f061ade2ea220f6ccfdb1b9ef4cf0fd))


### Build System

* drop the setup action in favour of Mise-pinned releases ([7739d48](https://github.com/woodleighschool/stemma/commit/7739d489f709ced5b26d28d453f37cb338ded2ac))
* publish the container through the release pipeline ([0f70cf1](https://github.com/woodleighschool/stemma/commit/0f70cf1adadbe1d1a09b119ce4c9fb6552b1c703))


### Continuous Integration

* test every supported release platform ([b581b29](https://github.com/woodleighschool/stemma/commit/b581b29fc2fe1a3efe2081753788c8556a1bffd6))


### Miscellaneous Chores

* **deps:** update xo/terminfo ([9cf6684](https://github.com/woodleighschool/stemma/commit/9cf668478ae0986b30c20074ac9c2332d53b3d6b))
* fix temp lint exclusions ([cfc045a](https://github.com/woodleighschool/stemma/commit/cfc045ac35f016bc63cd0b45be0e934a1441a046))
* **github-action:** update action ubuntu (24.04 → 26.04) ([#26](https://github.com/woodleighschool/stemma/issues/26)) ([84910f9](https://github.com/woodleighschool/stemma/commit/84910f917ed29a4b9b62277b200c7afb42106b5a))
* **github-action:** Update github-actions ([#29](https://github.com/woodleighschool/stemma/issues/29)) ([d489221](https://github.com/woodleighschool/stemma/commit/d489221b3e3e67f5c8fbd68c716de2589bb11f6e))
* **lint:** use nolint directives instead of exclusion rules ([93ce641](https://github.com/woodleighschool/stemma/commit/93ce64128e8ba08b96282c25315033da862e5460))
* **mise:** update mise tools ([#23](https://github.com/woodleighschool/stemma/issues/23)) ([50c5c18](https://github.com/woodleighschool/stemma/commit/50c5c1883bcf83be1217761afb3ef68eaf5c4869))
* **mise:** update tool node (26.8.2 → v26.9.0) ([#14](https://github.com/woodleighschool/stemma/issues/14)) ([03c924e](https://github.com/woodleighschool/stemma/commit/03c924efecb7b40ffac323321dbb86af3fd4576a))
* **mise:** update tool node (26.9.0 → v26.10.0) ([#40](https://github.com/woodleighschool/stemma/issues/40)) ([6e46bfd](https://github.com/woodleighschool/stemma/commit/6e46bfdc3eb39e1cee02ab1b5203f6d5e5232d83))
* **mise:** update tool npm:@commitlint/cli (21.2.2 → 21.2.3) ([#37](https://github.com/woodleighschool/stemma/issues/37)) ([302a1c2](https://github.com/woodleighschool/stemma/commit/302a1c22ba9742dad3cf712738e8297984faf8b6))
* **mise:** update tool oxfmt (0.68.0 → 0.69.0) ([#42](https://github.com/woodleighschool/stemma/issues/42)) ([6d7ec32](https://github.com/woodleighschool/stemma/commit/6d7ec32f21a36534c06f23fc318fb891b114c765))
* **mise:** update tool oxfmt (0.69.0 → 0.70.0) ([#43](https://github.com/woodleighschool/stemma/issues/43)) ([b3749a1](https://github.com/woodleighschool/stemma/commit/b3749a11a21afcf97047f081f038f9028b804490))
* **npm:** update dependency pnpm (12.4.1 → 12.5.1) ([#22](https://github.com/woodleighschool/stemma/issues/22)) ([52ed43b](https://github.com/woodleighschool/stemma/commit/52ed43bd93961205bc8dea3d7b68b8a878ac1978))
* **npm:** update dependency pnpm (12.5.1 → 12.6.0) ([#39](https://github.com/woodleighschool/stemma/issues/39)) ([b5dfc76](https://github.com/woodleighschool/stemma/commit/b5dfc76650613e157aa9300254960be454bbf8e4))

## [0.2.1](https://github.com/woodleighschool/stemma/compare/v0.2.0...v0.2.1) (2026-09-13)


### Bug Fixes

* bump mise deps, refresh lockfile ([92112f1](https://github.com/woodleighschool/stemma/commit/92112f1ce3abb7ccfdc3ac4a0cd61cf87c0c0f95))
* remove overflowing map allocation hints ([4a9d5af](https://github.com/woodleighschool/stemma/commit/4a9d5af9130389137feb577ef33972614bce5cdc))


### Miscellaneous Chores

* add ignore for node_modules in go.mod ([8233f49](https://github.com/woodleighschool/stemma/commit/8233f49a0dfec8071c67cf39c4fc5df072647c68))
* readme tweaks ([a266a82](https://github.com/woodleighschool/stemma/commit/a266a8209842d989e24b1b2530a20cea6888f741))

## [0.2.0](https://github.com/woodleighschool/stemma/compare/v0.1.0...v0.2.0) (2026-09-13)


### ⚠ BREAKING CHANGES

* separate builds from native software publication
* reconcile native software destinations
* support software catalogs and portable vendor artifacts
* distribute plugin bundles through OCI
* expose operations through the plugin protocol
* expand environment variables in configuration

### Features

* distribute plugin bundles through OCI ([9f07903](https://github.com/woodleighschool/stemma/commit/9f0790309c6e166bc0dac6ef11bcce101ac2e923))
* expand environment variables in configuration ([5604cb2](https://github.com/woodleighschool/stemma/commit/5604cb2dca1386e777e959f124a9336c893a8562))
* expose operations through the plugin protocol ([87cbf91](https://github.com/woodleighschool/stemma/commit/87cbf9153f0698670c6d52e3dc71f72cb91620bf))
* infer source filenames and name installer outputs ([ad32801](https://github.com/woodleighschool/stemma/commit/ad32801be9d4608f06434a287d02167f614a9aa8))
* load local plugins and prepare input locks ([e7e4d73](https://github.com/woodleighschool/stemma/commit/e7e4d73b0c2aa477c4076da3b1097c218dda80e7))
* reconcile native software destinations ([a4ab61f](https://github.com/woodleighschool/stemma/commit/a4ab61f8d1f7ca703d894201aa09ed51dd545f05))
* separate builds from native software publication ([092c906](https://github.com/woodleighschool/stemma/commit/092c906807cd6625fd4aeb49dd9326bb5baac576))
* support software catalogs and portable vendor artifacts ([9130bf7](https://github.com/woodleighschool/stemma/commit/9130bf78ea31bb73b7dced87f6c48ac282c7c21e))
* unify command progress and diagnostics ([4aee345](https://github.com/woodleighschool/stemma/commit/4aee345c40e4ab85c29885588f74a20900d67802))


### Bug Fixes

* normalize macOS source storage metadata ([c841201](https://github.com/woodleighschool/stemma/commit/c84120166ae7f245cf47219aed8a94701ca94162))
* prepare common vendor Mac installers ([47255c0](https://github.com/woodleighschool/stemma/commit/47255c08c0e98f24b52f998ef9ac6855ce0b3311))
* render grouped terminal progress ([beeb0dd](https://github.com/woodleighschool/stemma/commit/beeb0ddec952935dbe97a518bf7dbf36364df80d))


### Code Refactoring

* keep host architecture policy in destinations ([9fc2d57](https://github.com/woodleighschool/stemma/commit/9fc2d57cc3aecb9db2d11d73cbe872045e6fc794))
* scope Intune clients and simplify native icon rendering ([4bc469f](https://github.com/woodleighschool/stemma/commit/4bc469f7acafcb1c7793acb2cc4b99ce7b4c8a1d))
* tighten destination plugin boundaries ([0f10fce](https://github.com/woodleighschool/stemma/commit/0f10fcef286158abe1553ce4a73186d5bfac5a84))
* use package format primitives ([359e6db](https://github.com/woodleighschool/stemma/commit/359e6db61dbe3a5d1a5683d5fc76abe6dd009249))


### Documentation

* add Docusaurus docs ([273025a](https://github.com/woodleighschool/stemma/commit/273025aa07bb3d949bd2fe909c24fca6e2c84850))


### Miscellaneous Chores

* **deps:** update Go dependencies ([211b5cc](https://github.com/woodleighschool/stemma/commit/211b5ccf28841f78a763ceff7d8257bbdfc9ec8b))
* **mise:** update mise tools ([#11](https://github.com/woodleighschool/stemma/issues/11)) ([9eb7042](https://github.com/woodleighschool/stemma/commit/9eb7042482d7b00c872c149eea4a885f9a838ab5))
* **npm:** update dependency pnpm (12.3.4 → 12.4.1) ([#16](https://github.com/woodleighschool/stemma/issues/16)) ([823ef10](https://github.com/woodleighschool/stemma/commit/823ef109aac0c69bdc1ab9f52468b362e369e75d))
* remove redundant cpio dependency ([6f98459](https://github.com/woodleighschool/stemma/commit/6f98459c10a8771daa1b78e3d5d38298938107b9))
* strengthen Go linting and resolve findings ([53a4a02](https://github.com/woodleighschool/stemma/commit/53a4a02c60318b394f1d6c69acfd00b672de9da9))

## 0.1.0 (2026-09-06)


### Features

* adopt deployment SDKs and simplify local setup ([14778b5](https://github.com/woodleighschool/stemma/commit/14778b578e7393d6780a964f3f5ecd6b07d202c0))
* bootstrap stemma ([50ec7ea](https://github.com/woodleighschool/stemma/commit/50ec7ead044cf029cb5f901471acadc60949305d))
* publish configuration schema ([906440a](https://github.com/woodleighschool/stemma/commit/906440a67981243e9d85d826ad14e021ec565ce3))


### Tests

* narrow native CI and simplify fixtures ([64a2621](https://github.com/woodleighschool/stemma/commit/64a2621ee6a41d2c0960b655caef6b71a82750ea))


### Continuous Integration

* validate release archives and skip metadata checks ([95e706c](https://github.com/woodleighschool/stemma/commit/95e706c9479a0ffe0a21018346caee6e5cd0d30c))


### Miscellaneous Chores

* replace workflow lint task with local action hook ([d19dd0c](https://github.com/woodleighschool/stemma/commit/d19dd0cb0d8220c129d41ecfafa8e89fc8f2691f))
