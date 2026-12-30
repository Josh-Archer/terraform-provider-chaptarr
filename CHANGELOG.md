# Changelog

All notable changes to this project will be documented in this file. See [standard-version](https://github.com/conventional-changelog/standard-version) for commit guidelines.

## [0.11.29](https://github.com/Josh-Archer/terraform-provider-chaptarr/compare/v0.11.28...v0.11.29) (2026-12-30)


### Continuous Integration

* restore owner identity for daily vulnerability scan ([#178](https://github.com/Josh-Archer/terraform-provider-chaptarr/issues/178)) ([278695a](https://github.com/Josh-Archer/terraform-provider-chaptarr/commit/278695abf82f6bd8a453480d4ab72edc66d035f9))

## [0.11.28](https://github.com/Josh-Archer/terraform-provider-chaptarr/compare/v0.11.27...v0.11.28) (2026-12-28)


### Bug Fixes

* **ci:** retry Docker Hub fetches when starting native Chaptarr ([#160](https://github.com/Josh-Archer/terraform-provider-chaptarr/issues/160)) ([5966086](https://github.com/Josh-Archer/terraform-provider-chaptarr/commit/5966086147fb178e2d1a418ae002184980ef1c45))
* **client:** bound Retry-After parsing so huge or Inf values cannot skip backoff ([#163](https://github.com/Josh-Archer/terraform-provider-chaptarr/issues/163)) ([599ed3c](https://github.com/Josh-Archer/terraform-provider-chaptarr/commit/599ed3ccfc4bb02cb508128b85ab4e21c812b337))
* default test_before_apply and allow_destroy to false in plan and state ([#165](https://github.com/Josh-Archer/terraform-provider-chaptarr/issues/165)) ([7dbc0f6](https://github.com/Josh-Archer/terraform-provider-chaptarr/commit/7dbc0f67520f9c8da96d9743cbd9383693593ea4))
* hash postgres role passwords client-side and pin release GoReleaser ([#161](https://github.com/Josh-Archer/terraform-provider-chaptarr/issues/161)) ([ebf4711](https://github.com/Josh-Archer/terraform-provider-chaptarr/commit/ebf4711e26bb72d85bffe2f5b70d80ce25a69a90))
* **importer:** quote generated strings as HCL, not Go literals ([#167](https://github.com/Josh-Archer/terraform-provider-chaptarr/issues/167)) ([cf950fc](https://github.com/Josh-Archer/terraform-provider-chaptarr/commit/cf950fc501e911bf32a66546b3caf1bc15641967))
* **quality_definition:** preserve server-owned fields on update ([#171](https://github.com/Josh-Archer/terraform-provider-chaptarr/issues/171)) ([83daebd](https://github.com/Josh-Archer/terraform-provider-chaptarr/commit/83daebde470e0aad6a19768925e8f76dee03985c))
* reconcile OpenAPI drift for Chaptarr v0.9.1000 ([#151](https://github.com/Josh-Archer/terraform-provider-chaptarr/issues/151)) ([8a448d9](https://github.com/Josh-Archer/terraform-provider-chaptarr/commit/8a448d97aa49aa5696a9ff05f63a6b66a036831b))
* **tag:** keep configured label when Chaptarr lowercases it ([#169](https://github.com/Josh-Archer/terraform-provider-chaptarr/issues/169)) ([4974e6f](https://github.com/Josh-Archer/terraform-provider-chaptarr/commit/4974e6f32e794680edbfecf51973f90fdf9f4749))


### Build System

* **deps:** bump crazy-max/ghaction-import-gpg from 7.0.0 to 7.1.0 ([#158](https://github.com/Josh-Archer/terraform-provider-chaptarr/issues/158)) ([00f6cb5](https://github.com/Josh-Archer/terraform-provider-chaptarr/commit/00f6cb50e60302bae976b8bf7524280254cb159a))
* **deps:** bump googleapis/release-please-action from 5.0.0 to 5.0.3 ([#173](https://github.com/Josh-Archer/terraform-provider-chaptarr/issues/173)) ([3155720](https://github.com/Josh-Archer/terraform-provider-chaptarr/commit/315572037f9d1a11e5367c74070dd78801432ef7))
* **deps:** bump the codeql-action group across 1 directory with 3 updates ([#172](https://github.com/Josh-Archer/terraform-provider-chaptarr/issues/172)) ([b6e3bee](https://github.com/Josh-Archer/terraform-provider-chaptarr/commit/b6e3beed1c067301cac2362f42b221e87ec4e2f3))
* **deps:** bump the codeql-action group with 3 updates ([#157](https://github.com/Josh-Archer/terraform-provider-chaptarr/issues/157)) ([de778ad](https://github.com/Josh-Archer/terraform-provider-chaptarr/commit/de778ad5747c9bc3d4d6931463160791402bfe52))


### Continuous Integration

* check PR titles and note the TLS confirmation change in the CHANGELOG ([#153](https://github.com/Josh-Archer/terraform-provider-chaptarr/issues/153)) ([969e5ad](https://github.com/Josh-Archer/terraform-provider-chaptarr/commit/969e5ad44fdb8561b085f5fd4f5419fc1898216f))

## [0.11.27](https://github.com/Josh-Archer/terraform-provider-chaptarr/compare/v0.11.26...v0.11.27) (2026-12-01)


### ⚠ Behavior Changes

* **provider:** TLS verification can no longer be disabled with `insecure_skip_verify = true` alone. You must also set `confirm_insecure_skip_verify = true`; otherwise provider configuration fails with "TLS verification bypass requires confirmation". Configurations that already skip verification must add the confirmation attribute before upgrading ([#149](https://github.com/Josh-Archer/terraform-provider-chaptarr/pull/149)). Verification stays enabled by default.


### Bug Fixes

* harden PostgreSQL bridge credential resolution ([#143](https://github.com/Josh-Archer/terraform-provider-chaptarr/issues/143)) ([c7ec57c](https://github.com/Josh-Archer/terraform-provider-chaptarr/commit/c7ec57cd2a3be7479351d00a5985a4b3f84c4746))


### Build System

* **deps:** bump the codeql-action group with 3 updates ([#147](https://github.com/Josh-Archer/terraform-provider-chaptarr/issues/147)) ([8673ea8](https://github.com/Josh-Archer/terraform-provider-chaptarr/commit/8673ea821aed43fa690bff2ad8b6507f69e9b7c0))


### Continuous Integration

* monitor Go vulnerabilities on a schedule ([#144](https://github.com/Josh-Archer/terraform-provider-chaptarr/issues/144)) ([1fd0516](https://github.com/Josh-Archer/terraform-provider-chaptarr/commit/1fd05166164aee50e9b420174d32075d7db437a2))
* track registry installation failures ([#145](https://github.com/Josh-Archer/terraform-provider-chaptarr/issues/145)) ([bf62fe8](https://github.com/Josh-Archer/terraform-provider-chaptarr/commit/bf62fe8270911fdc3745cbf5b11ada0067f80b47))

## [0.11.26](https://github.com/Josh-Archer/terraform-provider-chaptarr/compare/v0.11.25...v0.11.26) (2026-11-25)


### Build System

* **deps:** bump actions/setup-go from 7.0.0 to 7.1.0 ([#141](https://github.com/Josh-Archer/terraform-provider-chaptarr/issues/141)) ([4f7f830](https://github.com/Josh-Archer/terraform-provider-chaptarr/commit/4f7f830a09765f143b8d96eeac6819c8c7163114))
* **deps:** bump the codeql-action group with 3 updates ([#140](https://github.com/Josh-Archer/terraform-provider-chaptarr/issues/140)) ([6a118ed](https://github.com/Josh-Archer/terraform-provider-chaptarr/commit/6a118ed495d37a57e3e9f520cb0d2cb96ba74740))

## [0.11.25](https://github.com/Josh-Archer/terraform-provider-chaptarr/compare/v0.11.24...v0.11.25) (2026-11-15)


### Bug Fixes

* **ci:** prepare release CLI and stable replay health ([#138](https://github.com/Josh-Archer/terraform-provider-chaptarr/issues/138)) ([319f4a9](https://github.com/Josh-Archer/terraform-provider-chaptarr/commit/319f4a96944a488b1425f8a43036fd3bc2652aae))

## [0.11.24](https://github.com/Josh-Archer/terraform-provider-chaptarr/compare/v0.11.23...v0.11.24) (2026-11-15)


### Bug Fixes

* **ci:** bootstrap Go caches on headless runners ([#137](https://github.com/Josh-Archer/terraform-provider-chaptarr/issues/137)) ([2595bf7](https://github.com/Josh-Archer/terraform-provider-chaptarr/commit/2595bf74543b01c3f2cd229e4cf3c28dac93b149))
* **ci:** use dedicated Release Please token ([#135](https://github.com/Josh-Archer/terraform-provider-chaptarr/issues/135)) ([cfcd591](https://github.com/Josh-Archer/terraform-provider-chaptarr/commit/cfcd591c148f36c6c21d265f0c06b652392ad6e6))

## [0.11.23](https://github.com/Josh-Archer/terraform-provider-chaptarr/compare/v0.11.22...v0.11.23) (2026-11-14)


### Bug Fixes

* **ci:** harden release publishing against missed HashiCorp registry syncs ([#124](https://github.com/Josh-Archer/terraform-provider-chaptarr/issues/124)) ([077cf02](https://github.com/Josh-Archer/terraform-provider-chaptarr/commit/077cf02feaa9f59a96efff56718f4d24527f19f8))
* **ci:** install pinned Terraform before unit tests ([#127](https://github.com/Josh-Archer/terraform-provider-chaptarr/issues/127)) ([c4e2a95](https://github.com/Josh-Archer/terraform-provider-chaptarr/commit/c4e2a95fbff2e0c7e00e35568ac8b0ae98b9ae87))
* **ci:** make replay library volume writable ([#134](https://github.com/Josh-Archer/terraform-provider-chaptarr/issues/134)) ([60a676e](https://github.com/Josh-Archer/terraform-provider-chaptarr/commit/60a676ee9358e51c9f84867df276667026c72cbe))
* **release:** avoid SIGPIPE race in validate-release-assets.sh ([#133](https://github.com/Josh-Archer/terraform-provider-chaptarr/issues/133)) ([c769ff5](https://github.com/Josh-Archer/terraform-provider-chaptarr/commit/c769ff5842a92cd3b284a0fe78320b12fe5ad569))

## [0.11.22](https://github.com/Josh-Archer/terraform-provider-chaptarr/compare/v0.11.21...v0.11.22) (2026-11-09)


### Features

* **importer:** generate HCL and import blocks from a live Chaptarr instance ([#122](https://github.com/Josh-Archer/terraform-provider-chaptarr/issues/122)) ([6201d10](https://github.com/Josh-Archer/terraform-provider-chaptarr/commit/6201d10f25eb9285d047c749bf7d13c08f5fd85b)), closes [#105](https://github.com/Josh-Archer/terraform-provider-chaptarr/issues/105)


### Documentation

* define provider 1.0 stability criteria ([#120](https://github.com/Josh-Archer/terraform-provider-chaptarr/issues/120)) ([31bb95b](https://github.com/Josh-Archer/terraform-provider-chaptarr/commit/31bb95bf0516d50c2d3a9ce1156ba5dcba8f81e5))


### Build System

* **deps:** bump the codeql-action group with 3 updates ([#118](https://github.com/Josh-Archer/terraform-provider-chaptarr/issues/118)) ([844f749](https://github.com/Josh-Archer/terraform-provider-chaptarr/commit/844f74949822092912eb51f9ceaf13c3b94bcba5))


### Continuous Integration

* port Seerr release-confidence gates ([#104](https://github.com/Josh-Archer/terraform-provider-chaptarr/issues/104)) ([#121](https://github.com/Josh-Archer/terraform-provider-chaptarr/issues/121)) ([f6529b2](https://github.com/Josh-Archer/terraform-provider-chaptarr/commit/f6529b2f7376535c3d4b96dd6cf89a9a77951542))

## [0.11.21](https://github.com/Josh-Archer/terraform-provider-chaptarr/compare/v0.11.20...v0.11.21) (2026-11-05)


### Continuous Integration

* restore CodeQL pull_request trigger for the required check ([#116](https://github.com/Josh-Archer/terraform-provider-chaptarr/issues/116)) ([ea1e1b3](https://github.com/Josh-Archer/terraform-provider-chaptarr/commit/ea1e1b3da643864fba42fecd8d96dfea8180c148))
* run release-please PR checks on GitHub-hosted runners ([#114](https://github.com/Josh-Archer/terraform-provider-chaptarr/issues/114)) ([f6e46e4](https://github.com/Josh-Archer/terraform-provider-chaptarr/commit/f6e46e4c2e347c7c9bedca178267a84b1fa70538))
* wait for native Chaptarr credential on a deadline and surface its log ([#115](https://github.com/Josh-Archer/terraform-provider-chaptarr/issues/115)) ([91fe4df](https://github.com/Josh-Archer/terraform-provider-chaptarr/commit/91fe4df1d156e191bd4cb2b2dba0727fad1e16c2))

## [0.11.20](https://github.com/Josh-Archer/terraform-provider-chaptarr/compare/v0.11.19...v0.11.20) (2026-11-04)


### Bug Fixes

* **postgres_database:** compute ID from resolved values and replace on host/role change ([#102](https://github.com/Josh-Archer/terraform-provider-chaptarr/issues/102)) ([546d5c2](https://github.com/Josh-Archer/terraform-provider-chaptarr/commit/546d5c23b93b295a903f8370e924fe980029cd9e)), closes [#101](https://github.com/Josh-Archer/terraform-provider-chaptarr/issues/101)


### Build System

* **deps:** bump the codeql-action group with 3 updates ([#107](https://github.com/Josh-Archer/terraform-provider-chaptarr/issues/107)) ([6cd71f9](https://github.com/Josh-Archer/terraform-provider-chaptarr/commit/6cd71f9fe036453caf7ee6dccba949cb7ea65c9c))


### Continuous Integration

* drop pull_request trigger from CodeQL ([#112](https://github.com/Josh-Archer/terraform-provider-chaptarr/issues/112)) ([3015f78](https://github.com/Josh-Archer/terraform-provider-chaptarr/commit/3015f78804775195de2143872989300ecf88ee09))
* run on the shared UECB runner pool ([#111](https://github.com/Josh-Archer/terraform-provider-chaptarr/issues/111)) ([c27db87](https://github.com/Josh-Archer/terraform-provider-chaptarr/commit/c27db8750fd25414568e214d4a5f5a14868eacc7))

## [0.11.19](https://github.com/Josh-Archer/terraform-provider-chaptarr/compare/v0.11.18...v0.11.19) (2026-10-22)


### Features

* manage series narrators and variants ([#93](https://github.com/Josh-Archer/terraform-provider-chaptarr/issues/93)) ([a566670](https://github.com/Josh-Archer/terraform-provider-chaptarr/commit/a56667068308fceec50821072bb46648869f4ac1))
* support reordering delay profiles ([#94](https://github.com/Josh-Archer/terraform-provider-chaptarr/issues/94)) ([ef126d4](https://github.com/Josh-Archer/terraform-provider-chaptarr/commit/ef126d42a728733f7e7d144827a13c6fa527d4e0))


### Bug Fixes

* **deps:** bump Go to 1.26.10 to clear GO-2026-6809 ([#100](https://github.com/Josh-Archer/terraform-provider-chaptarr/issues/100)) ([7807c9c](https://github.com/Josh-Archer/terraform-provider-chaptarr/commit/7807c9c197dd103991c885e46cbc21183baf941d))
* track OpenAPI drift against upstream releases ([#99](https://github.com/Josh-Archer/terraform-provider-chaptarr/issues/99)) ([f73e5c0](https://github.com/Josh-Archer/terraform-provider-chaptarr/commit/f73e5c02e761d7533021352b9d552ffaf1bb6a7a))


### Build System

* **deps:** bump goreleaser/goreleaser-action from 7.2.3 to 7.3.0 ([#97](https://github.com/Josh-Archer/terraform-provider-chaptarr/issues/97)) ([0cbd045](https://github.com/Josh-Archer/terraform-provider-chaptarr/commit/0cbd045b120642769c8ad23b206c6e544bd09408))
* **deps:** bump the codeql-action group with 3 updates ([#96](https://github.com/Josh-Archer/terraform-provider-chaptarr/issues/96)) ([9be5967](https://github.com/Josh-Archer/terraform-provider-chaptarr/commit/9be5967af5e7c2af52293efe5157b5b79dd29885))

## [0.11.18](https://github.com/Josh-Archer/terraform-provider-chaptarr/compare/v0.11.17...v0.11.18) (2026-10-17)


### Features

* add queue data sources ([#91](https://github.com/Josh-Archer/terraform-provider-chaptarr/issues/91)) ([98cc713](https://github.com/Josh-Archer/terraform-provider-chaptarr/commit/98cc713e71d9cd682358a80f6c8f35a2376c6ea4))

## [0.11.17](https://github.com/Josh-Archer/terraform-provider-chaptarr/compare/v0.11.16...v0.11.17) (2026-10-15)


### Build System

* **deps:** bump the codeql-action group with 3 updates ([#89](https://github.com/Josh-Archer/terraform-provider-chaptarr/issues/89)) ([40560c9](https://github.com/Josh-Archer/terraform-provider-chaptarr/commit/40560c9a9b011d32f624aa4e5a792bedcff204ce))

## [0.11.16](https://github.com/Josh-Archer/terraform-provider-chaptarr/compare/v0.11.15...v0.11.16) (2026-10-13)


### Bug Fixes

* **deps:** bump Go to 1.26.9 and x/net to v0.60.0 to clear govulncheck findings ([#88](https://github.com/Josh-Archer/terraform-provider-chaptarr/issues/88)) ([8db1859](https://github.com/Josh-Archer/terraform-provider-chaptarr/commit/8db18596e39a27364f35c06b91af46ca4658da54))
* **provider:** escape database DSN parameters and validate ssl mode ([#86](https://github.com/Josh-Archer/terraform-provider-chaptarr/issues/86)) ([469d568](https://github.com/Josh-Archer/terraform-provider-chaptarr/commit/469d568f4687e9b38a364f3720b8cd67e85cf71c))
* **provider:** grant app role to admin user in database setup ([#84](https://github.com/Josh-Archer/terraform-provider-chaptarr/issues/84)) ([49854bd](https://github.com/Josh-Archer/terraform-provider-chaptarr/commit/49854bdcea73b9b376f84ad28442560f2bd08482))
* **provider:** handle database setup password and grant errors ([#85](https://github.com/Josh-Archer/terraform-provider-chaptarr/issues/85)) ([5554d54](https://github.com/Josh-Archer/terraform-provider-chaptarr/commit/5554d545323aba0cf86c240fbc7d12196e5109a8))


### Build System

* **deps:** bump the codeql-action group with 3 updates ([#76](https://github.com/Josh-Archer/terraform-provider-chaptarr/issues/76)) ([767231c](https://github.com/Josh-Archer/terraform-provider-chaptarr/commit/767231c8f6f6e0db4059269c88b42114f8c3a4ce))
* **deps:** bump the codeql-action group with 3 updates ([#87](https://github.com/Josh-Archer/terraform-provider-chaptarr/issues/87)) ([4a06002](https://github.com/Josh-Archer/terraform-provider-chaptarr/commit/4a06002f771e7271627a52e2ff7bc7c0fde16bf6))

## [0.11.15](https://github.com/Josh-Archer/terraform-provider-chaptarr/compare/v0.11.14...v0.11.15) (2026-09-17)


### Build System

* **deps:** bump google.golang.org/grpc from 1.83.1 to 1.83.2 ([#73](https://github.com/Josh-Archer/terraform-provider-chaptarr/issues/73)) ([f2a0f89](https://github.com/Josh-Archer/terraform-provider-chaptarr/commit/f2a0f8968cbb59f6efb22bf1aa1fa04ad7c5bd24))
* **deps:** bump the codeql-action group with 3 updates ([#74](https://github.com/Josh-Archer/terraform-provider-chaptarr/issues/74)) ([02a4596](https://github.com/Josh-Archer/terraform-provider-chaptarr/commit/02a4596ee3da3c0d7de71d2c6c8f51fdc42df6f0))

## [0.11.14](https://github.com/Josh-Archer/terraform-provider-chaptarr/compare/v0.11.13...v0.11.14) (2026-09-03)


### Build System

* **deps:** bump google.golang.org/grpc from 1.82.1 to 1.83.1 ([#71](https://github.com/Josh-Archer/terraform-provider-chaptarr/issues/71)) ([f33e390](https://github.com/Josh-Archer/terraform-provider-chaptarr/commit/f33e3909eb873acc81a945d01b585fc3b8f30e82))

## [0.11.13](https://github.com/Josh-Archer/terraform-provider-chaptarr/compare/v0.11.12...v0.11.13) (2026-08-31)


### Build System

* **deps:** bump the codeql-action group with 3 updates ([#69](https://github.com/Josh-Archer/terraform-provider-chaptarr/issues/69)) ([8203b8f](https://github.com/Josh-Archer/terraform-provider-chaptarr/commit/8203b8f22ecabfd0d8028e4c3ca2035ce08ef8a8))

## [0.11.12](https://github.com/Josh-Archer/terraform-provider-chaptarr/compare/v0.11.11...v0.11.12) (2026-08-27)


### Features

* **provider:** implement remaining planned read-only data sources ([#67](https://github.com/Josh-Archer/terraform-provider-chaptarr/issues/67)) ([6d9b3a6](https://github.com/Josh-Archer/terraform-provider-chaptarr/commit/6d9b3a6d70da081384fead8991d3a7f8ec6bd5b7))

## [0.11.11](https://github.com/Josh-Archer/terraform-provider-chaptarr/compare/v0.11.10...v0.11.11) (2026-08-27)


### Bug Fixes

* **ci:** configure goreleaser mode: append for existing releases ([#64](https://github.com/Josh-Archer/terraform-provider-chaptarr/issues/64)) ([295eaf6](https://github.com/Josh-Archer/terraform-provider-chaptarr/commit/295eaf658b1ec2d761daceaeb6e255f1efdde86d))
* **ci:** support unsigned asset validation and fix registry query url ([#66](https://github.com/Josh-Archer/terraform-provider-chaptarr/issues/66)) ([077b613](https://github.com/Josh-Archer/terraform-provider-chaptarr/commit/077b613a460b9fceecc70ea67e02fcd64ac71470))

## [0.11.10](https://github.com/Josh-Archer/terraform-provider-chaptarr/compare/v0.11.9...v0.11.10) (2026-08-26)


### Features

* sync OpenAPI contract to Chaptarr v0.9.929 and update CodeQL to v4.37.8 ([#61](https://github.com/Josh-Archer/terraform-provider-chaptarr/issues/61)) ([078a2a2](https://github.com/Josh-Archer/terraform-provider-chaptarr/commit/078a2a2759faa878a441ab9f1b9992d9f8656878))


### Bug Fixes

* **ci:** check release asset completeness and validate assets in release.yml ([#63](https://github.com/Josh-Archer/terraform-provider-chaptarr/issues/63)) ([ffb84ea](https://github.com/Josh-Archer/terraform-provider-chaptarr/commit/ffb84ea9b693368dcf36b77a3f4fe7288155f380))

## [0.11.9](https://github.com/Josh-Archer/terraform-provider-chaptarr/compare/v0.11.8...v0.11.9) (2026-08-24)


### Bug Fixes

* **ci:** remove environment gate from release.yml for zero-click publishing ([#55](https://github.com/Josh-Archer/terraform-provider-chaptarr/issues/55)) ([bde2a63](https://github.com/Josh-Archer/terraform-provider-chaptarr/commit/bde2a6360d4f5c8588445531e09a12454fb0df31))


### Build System

* **deps:** bump googleapis/release-please-action from 4.1.3 to 5.0.0 ([#60](https://github.com/Josh-Archer/terraform-provider-chaptarr/issues/60)) ([2c32033](https://github.com/Josh-Archer/terraform-provider-chaptarr/commit/2c3203367edb6afcc60c096c1d3f690214696601))

## [0.11.8](https://github.com/Josh-Archer/terraform-provider-chaptarr/compare/v0.11.7...v0.11.8) (2026-08-21)


### Features

* **ci:** release automation with release-please, tag-on-merge, and registry verification ([#53](https://github.com/Josh-Archer/terraform-provider-chaptarr/issues/53)) ([bde6387](https://github.com/Josh-Archer/terraform-provider-chaptarr/commit/bde638720b3fb074385ee2ff157a987133c6b761))

## [0.11.7](https://github.com/Josh-Archer/terraform-provider-chaptarr/releases/tag/v0.11.7) (2026-08-20)

### Bug Fixes
* quality-profile Update merges GET names, accepts Unknown Text, and preserves computed attributes.
