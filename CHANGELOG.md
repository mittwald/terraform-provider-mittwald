## [1.16.14](https://github.com/mittwald/terraform-provider-mittwald/compare/v1.16.13...v1.16.14) (2027-01-01)

## [1.16.13](https://github.com/mittwald/terraform-provider-mittwald/compare/v1.16.12...v1.16.13) (2026-12-31)

## [1.16.12](https://github.com/mittwald/terraform-provider-mittwald/compare/v1.16.11...v1.16.12) (2026-12-30)

## [1.16.11](https://github.com/mittwald/terraform-provider-mittwald/compare/v1.16.10...v1.16.11) (2026-12-29)

## [1.16.10](https://github.com/mittwald/terraform-provider-mittwald/compare/v1.16.9...v1.16.10) (2026-12-28)

## [1.16.9](https://github.com/mittwald/terraform-provider-mittwald/compare/v1.16.8...v1.16.9) (2026-12-25)

## [1.16.8](https://github.com/mittwald/terraform-provider-mittwald/compare/v1.16.7...v1.16.8) (2026-12-24)

## [1.16.7](https://github.com/mittwald/terraform-provider-mittwald/compare/v1.16.6...v1.16.7) (2026-12-23)

## [1.16.6](https://github.com/mittwald/terraform-provider-mittwald/compare/v1.16.5...v1.16.6) (2026-12-22)

## [1.16.5](https://github.com/mittwald/terraform-provider-mittwald/compare/v1.16.4...v1.16.5) (2026-12-21)

## [1.16.4](https://github.com/mittwald/terraform-provider-mittwald/compare/v1.16.3...v1.16.4) (2026-12-18)

## [1.16.3](https://github.com/mittwald/terraform-provider-mittwald/compare/v1.16.2...v1.16.3) (2026-12-17)

## [1.16.2](https://github.com/mittwald/terraform-provider-mittwald/compare/v1.16.1...v1.16.2) (2026-12-16)

## [1.16.1](https://github.com/mittwald/terraform-provider-mittwald/compare/v1.16.0...v1.16.1) (2026-12-15)

# [1.16.0](https://github.com/mittwald/terraform-provider-mittwald/compare/v1.15.1...v1.16.0) (2026-12-14)


### Features

* **app:** add `auto_updates` and deprecate `update_policy` (api-client-go 0.2.258) ([#547](https://github.com/mittwald/terraform-provider-mittwald/issues/547)) ([106f62c](https://github.com/mittwald/terraform-provider-mittwald/commit/106f62cfeeff59757c458d3712ed0dd72c63604b))

## [1.15.1](https://github.com/mittwald/terraform-provider-mittwald/compare/v1.15.0...v1.15.1) (2026-12-03)

# [1.15.0](https://github.com/mittwald/terraform-provider-mittwald/compare/v1.14.1...v1.15.0) (2026-12-02)


### Bug Fixes

* **app:** send version and user_inputs in the app installation patch on update ([#533](https://github.com/mittwald/terraform-provider-mittwald/issues/533)) ([5671937](https://github.com/mittwald/terraform-provider-mittwald/commit/5671937c78174b1ca8c27653e515f050b36cb8c1))
* **container_stack:** use x-update-schedule instead of the deprecated updateSchedule request field ([#536](https://github.com/mittwald/terraform-provider-mittwald/issues/536)) ([7ca7a0d](https://github.com/mittwald/terraform-provider-mittwald/commit/7ca7a0d78be92090e8057f9b5bf5b70d8277a46a))
* **cronjob:** always send target on update ([#531](https://github.com/mittwald/terraform-provider-mittwald/issues/531)) ([5d5c65f](https://github.com/mittwald/terraform-provider-mittwald/commit/5d5c65fc1875c83de3999dad4949e91f9bbd2108))


### Features

* **database:** upgrade MySQL and Redis database versions in place ([#540](https://github.com/mittwald/terraform-provider-mittwald/issues/540)) ([fac42a8](https://github.com/mittwald/terraform-provider-mittwald/commit/fac42a87c8ebf71829e866e9a77c21fb21629276)), closes [#535](https://github.com/mittwald/terraform-provider-mittwald/issues/535)
* **mysql_database:** add `user.description` attribute ([#541](https://github.com/mittwald/terraform-provider-mittwald/issues/541)) ([bfe1f3c](https://github.com/mittwald/terraform-provider-mittwald/commit/bfe1f3ca551fff4d4a6159a507d9924db929480d))

## [1.14.1](https://github.com/mittwald/terraform-provider-mittwald/compare/v1.14.0...v1.14.1) (2026-11-30)

# [1.14.0](https://github.com/mittwald/terraform-provider-mittwald/compare/v1.13.3...v1.14.0) (2026-11-24)


### Features

* **ai:** support multiple AI hosting plans per customer ([#471](https://github.com/mittwald/terraform-provider-mittwald/issues/471)) ([b4fd351](https://github.com/mittwald/terraform-provider-mittwald/commit/b4fd3519c742164a7f35fae952afd22fcef867eb))
* **container_stack:** manage stacks without relying on a default stack ([#502](https://github.com/mittwald/terraform-provider-mittwald/issues/502)) ([519f4f9](https://github.com/mittwald/terraform-provider-mittwald/commit/519f4f9af54f66392cb200d1943fc4431dd6bae9)), closes [mittwald/cli#2146](https://github.com/mittwald/cli/issues/2146)
* **virtualhost:** allow disabling ACME certificate issuance ([#528](https://github.com/mittwald/terraform-provider-mittwald/issues/528)) ([fed073e](https://github.com/mittwald/terraform-provider-mittwald/commit/fed073e7751a6c4524f14ccff24a45e80c6f7cf8))

## [1.13.3](https://github.com/mittwald/terraform-provider-mittwald/compare/v1.13.2...v1.13.3) (2026-11-19)


### Bug Fixes

* **email-outbox:** remove resource from state when outbox no longer exists ([#526](https://github.com/mittwald/terraform-provider-mittwald/issues/526)) ([12c47b0](https://github.com/mittwald/terraform-provider-mittwald/commit/12c47b0fd4dd230860cd9936f9bc9c649915a943)), closes [#525](https://github.com/mittwald/terraform-provider-mittwald/issues/525)

## [1.13.2](https://github.com/mittwald/terraform-provider-mittwald/compare/v1.13.1...v1.13.2) (2026-11-18)


### Bug Fixes

* **cronjob:** remove resource from state when cron job no longer exists ([#525](https://github.com/mittwald/terraform-provider-mittwald/issues/525)) ([c42fa61](https://github.com/mittwald/terraform-provider-mittwald/commit/c42fa614acb47779203ba8e23195012094498e65))

## [1.13.1](https://github.com/mittwald/terraform-provider-mittwald/compare/v1.13.0...v1.13.1) (2026-11-08)


### Bug Fixes

* **app:** require a leading "/" in installation_path ([#523](https://github.com/mittwald/terraform-provider-mittwald/issues/523)) ([2209265](https://github.com/mittwald/terraform-provider-mittwald/commit/22092654c018f9aeb01ebbef5228cf0be77cfd9b))

# [1.13.0](https://github.com/mittwald/terraform-provider-mittwald/compare/v1.12.0...v1.13.0) (2026-11-03)


### Bug Fixes

* **container_stack:** send container description via x-description ([#520](https://github.com/mittwald/terraform-provider-mittwald/issues/520)) ([2e3aae0](https://github.com/mittwald/terraform-provider-mittwald/commit/2e3aae02e9f0994c93593710cb70066830b51c9c)), closes [#477](https://github.com/mittwald/terraform-provider-mittwald/issues/477)
* **mysql_database:** send access_level/external_access changes to the API ([#490](https://github.com/mittwald/terraform-provider-mittwald/issues/490)) ([35ea8c6](https://github.com/mittwald/terraform-provider-mittwald/commit/35ea8c683a61da161e72ff52b78595855c57ac29)), closes [#504](https://github.com/mittwald/terraform-provider-mittwald/issues/504) [#481](https://github.com/mittwald/terraform-provider-mittwald/issues/481)


### Features

* **app:** allow setting installation_path on create ([#491](https://github.com/mittwald/terraform-provider-mittwald/issues/491)) ([8b348c4](https://github.com/mittwald/terraform-provider-mittwald/commit/8b348c455a4ab3a350688e5d49046d19c52fb430)), closes [#475](https://github.com/mittwald/terraform-provider-mittwald/issues/475)
* **app:** expose update_constraint on the mittwald_app data source ([#519](https://github.com/mittwald/terraform-provider-mittwald/issues/519)) ([1be40a9](https://github.com/mittwald/terraform-provider-mittwald/commit/1be40a920f4158ca6b5423ca78cdda6f78d8ff5a))

# [1.12.0](https://github.com/mittwald/terraform-provider-mittwald/compare/v1.11.15...v1.12.0) (2026-10-28)


### Features

* **app:** support the PHP-Worker app as "php-worker" ([#517](https://github.com/mittwald/terraform-provider-mittwald/issues/517)) ([fafed6f](https://github.com/mittwald/terraform-provider-mittwald/commit/fafed6fb4fdee15abacda49e5496a16024ed3745)), closes [#515](https://github.com/mittwald/terraform-provider-mittwald/issues/515)

## [1.11.15](https://github.com/mittwald/terraform-provider-mittwald/compare/v1.11.14...v1.11.15) (2026-10-27)

## [1.11.14](https://github.com/mittwald/terraform-provider-mittwald/compare/v1.11.13...v1.11.14) (2026-10-26)

## [1.11.13](https://github.com/mittwald/terraform-provider-mittwald/compare/v1.11.12...v1.11.13) (2026-10-23)

## [1.11.12](https://github.com/mittwald/terraform-provider-mittwald/compare/v1.11.11...v1.11.12) (2026-10-20)

## [1.11.11](https://github.com/mittwald/terraform-provider-mittwald/compare/v1.11.10...v1.11.11) (2026-10-19)

## [1.11.10](https://github.com/mittwald/terraform-provider-mittwald/compare/v1.11.9...v1.11.10) (2026-10-15)

## [1.11.9](https://github.com/mittwald/terraform-provider-mittwald/compare/v1.11.8...v1.11.9) (2026-10-12)

## [1.11.8](https://github.com/mittwald/terraform-provider-mittwald/compare/v1.11.7...v1.11.8) (2026-10-09)

## [1.11.7](https://github.com/mittwald/terraform-provider-mittwald/compare/v1.11.6...v1.11.7) (2026-10-08)


### Bug Fixes

* **mysql_database:** send user.external_access in the create request ([#504](https://github.com/mittwald/terraform-provider-mittwald/issues/504)) ([9e70762](https://github.com/mittwald/terraform-provider-mittwald/commit/9e70762bbfd14927951faec366e88613f2c08a28)), closes [#481](https://github.com/mittwald/terraform-provider-mittwald/issues/481) [#490](https://github.com/mittwald/terraform-provider-mittwald/issues/490)

## [1.11.6](https://github.com/mittwald/terraform-provider-mittwald/compare/v1.11.5...v1.11.6) (2026-09-21)

## [1.11.5](https://github.com/mittwald/terraform-provider-mittwald/compare/v1.11.4...v1.11.5) (2026-09-18)


### Bug Fixes

* **virtualhost:** retry ingress read on permission-denied to fix race on mass create ([#498](https://github.com/mittwald/terraform-provider-mittwald/issues/498)) ([1a59078](https://github.com/mittwald/terraform-provider-mittwald/commit/1a5907878bf95db80070a65a6a5eca920eabbccc)), closes [#449](https://github.com/mittwald/terraform-provider-mittwald/issues/449) [#497](https://github.com/mittwald/terraform-provider-mittwald/issues/497)

## [1.11.4](https://github.com/mittwald/terraform-provider-mittwald/compare/v1.11.3...v1.11.4) (2026-09-14)


### Bug Fixes

* **project:** customer_id property must be re-used from state when unknown ([#496](https://github.com/mittwald/terraform-provider-mittwald/issues/496)) ([33e17fb](https://github.com/mittwald/terraform-provider-mittwald/commit/33e17fb6270e62a9878b3cc11abe8cb7e8cde266))

## [1.11.3](https://github.com/mittwald/terraform-provider-mittwald/compare/v1.11.2...v1.11.3) (2026-09-11)


### Bug Fixes

* **container_registry:** expose credentials.valid ([#479](https://github.com/mittwald/terraform-provider-mittwald/issues/479)) ([a2542d3](https://github.com/mittwald/terraform-provider-mittwald/commit/a2542d3f8eb0a3cd214f089d86d6c31d6e3e5afa))
* **cronjob:** expose active, concurrency_policy, timeout and short_id ([#483](https://github.com/mittwald/terraform-provider-mittwald/issues/483)) ([ed0fe43](https://github.com/mittwald/terraform-provider-mittwald/commit/ed0fe4329e6ba037ebf755687406feacb5ff5fce))
* **datasources:** expose missing API fields in user, article, container_image and systemsoftware data sources ([#487](https://github.com/mittwald/terraform-provider-mittwald/issues/487)) ([927b114](https://github.com/mittwald/terraform-provider-mittwald/commit/927b1147564b82b9478ecb40c009b95b98470bbe))
* **mysql_database:** expose status, created_at, external_hostname and user access_ip_mask ([#480](https://github.com/mittwald/terraform-provider-mittwald/issues/480)) ([86c3fb9](https://github.com/mittwald/terraform-provider-mittwald/commit/86c3fb9bc859bbf657ec24de719ebbe66f1fecfc))
* **redis_database:** expose port ([#482](https://github.com/mittwald/terraform-provider-mittwald/issues/482)) ([2a5a190](https://github.com/mittwald/terraform-provider-mittwald/commit/2a5a190f14ef7fbc678c9711427306fcd3975dd7))
* **tls_certificate:** expose certificate validity and metadata fields ([#486](https://github.com/mittwald/terraform-provider-mittwald/issues/486)) ([e4d3edb](https://github.com/mittwald/terraform-provider-mittwald/commit/e4d3edbb3bbd0e9ce034529d530f149011754713))

## [1.11.2](https://github.com/mittwald/terraform-provider-mittwald/compare/v1.11.1...v1.11.2) (2026-09-08)

## [1.11.1](https://github.com/mittwald/terraform-provider-mittwald/compare/v1.11.0...v1.11.1) (2026-09-07)

# [1.11.0](https://github.com/mittwald/terraform-provider-mittwald/compare/v1.10.15...v1.11.0) (2026-09-04)


### Features

* **project:** support ordering stand-alone projects ([#443](https://github.com/mittwald/terraform-provider-mittwald/issues/443)) ([c8e1682](https://github.com/mittwald/terraform-provider-mittwald/commit/c8e168205b72e2decad60f43ced5a79f562badd1))

## [1.10.15](https://github.com/mittwald/terraform-provider-mittwald/compare/v1.10.14...v1.10.15) (2026-09-03)


### Bug Fixes

* **container_stack:** drop deprecated schedule endpoint, fold into UpdateStack ([#467](https://github.com/mittwald/terraform-provider-mittwald/issues/467)) ([a4a510a](https://github.com/mittwald/terraform-provider-mittwald/commit/a4a510afd66135134b6023dae91c873145226fb9)), closes [#465](https://github.com/mittwald/terraform-provider-mittwald/issues/465)

## [1.10.14](https://github.com/mittwald/terraform-provider-mittwald/compare/v1.10.13...v1.10.14) (2026-08-31)

## [1.10.13](https://github.com/mittwald/terraform-provider-mittwald/compare/v1.10.12...v1.10.13) (2026-08-05)

## [1.10.12](https://github.com/mittwald/terraform-provider-mittwald/compare/v1.10.11...v1.10.12) (2026-07-31)


### Bug Fixes

* **article:** paginate list-articles to fetch all results ([#455](https://github.com/mittwald/terraform-provider-mittwald/issues/455)) ([73701c0](https://github.com/mittwald/terraform-provider-mittwald/commit/73701c0e281e52566088d4c6668c22b2959ddccd))

## [1.10.11](https://github.com/mittwald/terraform-provider-mittwald/compare/v1.10.10...v1.10.11) (2026-07-30)


### Bug Fixes

* **container_stack:** make timeouts configurable ([#454](https://github.com/mittwald/terraform-provider-mittwald/issues/454)) ([7c938bf](https://github.com/mittwald/terraform-provider-mittwald/commit/7c938bf19c71ec6dd2fbc80be76ec7df1285a1ce)), closes [#449](https://github.com/mittwald/terraform-provider-mittwald/issues/449)
* **project:** honour configurable timeouts and tolerate a missing default ingress ([#449](https://github.com/mittwald/terraform-provider-mittwald/issues/449)) ([cc1f3ad](https://github.com/mittwald/terraform-provider-mittwald/commit/cc1f3ad41d92122719978b28aa7ff881cc781a3c))

## [1.10.10](https://github.com/mittwald/terraform-provider-mittwald/compare/v1.10.9...v1.10.10) (2026-07-24)

## [1.10.9](https://github.com/mittwald/terraform-provider-mittwald/compare/v1.10.8...v1.10.9) (2026-07-22)

## [1.10.8](https://github.com/mittwald/terraform-provider-mittwald/compare/v1.10.7...v1.10.8) (2026-07-20)

## [1.10.7](https://github.com/mittwald/terraform-provider-mittwald/compare/v1.10.6...v1.10.7) (2026-07-17)


### Bug Fixes

* **app:** wait for installation readiness around create and update ([#404](https://github.com/mittwald/terraform-provider-mittwald/issues/404)) ([00e0ea8](https://github.com/mittwald/terraform-provider-mittwald/commit/00e0ea830089c16f580cdff8f2f6374cd8ee096c)), closes [#399](https://github.com/mittwald/terraform-provider-mittwald/issues/399) [#402](https://github.com/mittwald/terraform-provider-mittwald/issues/402)

## [1.10.6](https://github.com/mittwald/terraform-provider-mittwald/compare/v1.10.5...v1.10.6) (2026-07-15)

## [1.10.5](https://github.com/mittwald/terraform-provider-mittwald/compare/v1.10.4...v1.10.5) (2026-07-14)

## [1.10.4](https://github.com/mittwald/terraform-provider-mittwald/compare/v1.10.3...v1.10.4) (2026-07-13)

## [1.10.3](https://github.com/mittwald/terraform-provider-mittwald/compare/v1.10.2...v1.10.3) (2026-07-08)

## [1.10.2](https://github.com/mittwald/terraform-provider-mittwald/compare/v1.10.1...v1.10.2) (2026-07-06)

# [1.10.0](https://github.com/mittwald/terraform-provider-mittwald/compare/v1.9.6...v1.10.0) (2026-07-02)


### Bug Fixes

* **app:** set system software in app installation request ([#428](https://github.com/mittwald/terraform-provider-mittwald/issues/428)) ([b125067](https://github.com/mittwald/terraform-provider-mittwald/commit/b1250672b3928ab67b3871d9f8b903ac86c19597))


### Features

* **container_stack:** support update schedules ([#368](https://github.com/mittwald/terraform-provider-mittwald/issues/368)) ([2b49582](https://github.com/mittwald/terraform-provider-mittwald/commit/2b49582c65940ee04348d71a0c9f7e536355b381))

## [1.9.6](https://github.com/mittwald/terraform-provider-mittwald/compare/v1.9.5...v1.9.6) (2026-06-30)


### Bug Fixes

* **release:** disable SBOM publishing temporarily to work around issues in terraform registry sync ([#424](https://github.com/mittwald/terraform-provider-mittwald/issues/424)) ([c9c4aff](https://github.com/mittwald/terraform-provider-mittwald/commit/c9c4aff9f87d402163f810a38ca1f57b4c1e2ac2)), closes [#422](https://github.com/mittwald/terraform-provider-mittwald/issues/422)

## [1.9.5](https://github.com/mittwald/terraform-provider-mittwald/compare/v1.9.4...v1.9.5) (2026-06-29)

## [1.9.4](https://github.com/mittwald/terraform-provider-mittwald/compare/v1.9.3...v1.9.4) (2026-06-26)

## [1.9.3](https://github.com/mittwald/terraform-provider-mittwald/compare/v1.9.2...v1.9.3) (2026-06-25)

## [1.9.2](https://github.com/mittwald/terraform-provider-mittwald/compare/v1.9.1...v1.9.2) (2026-06-24)

## [1.9.1](https://github.com/mittwald/terraform-provider-mittwald/compare/v1.9.0...v1.9.1) (2026-06-23)

# [1.9.0](https://github.com/mittwald/terraform-provider-mittwald/compare/v1.8.5...v1.9.0) (2026-06-22)


### Features

* **cronjob:** add container targets and migrate to target-based API mapping ([#375](https://github.com/mittwald/terraform-provider-mittwald/issues/375)) ([fac6555](https://github.com/mittwald/terraform-provider-mittwald/commit/fac6555290bc57f0a1efa98e4a0a95bc7b5f3591))
* **project:** add mittwald_project data source ([#413](https://github.com/mittwald/terraform-provider-mittwald/issues/413)) ([4369498](https://github.com/mittwald/terraform-provider-mittwald/commit/436949883c6e9f16b2878604b6e8f6bce5c072fd)), closes [#398](https://github.com/mittwald/terraform-provider-mittwald/issues/398)
* **server:** add mittwald_server resource and data source ([#415](https://github.com/mittwald/terraform-provider-mittwald/issues/415)) ([d37e926](https://github.com/mittwald/terraform-provider-mittwald/commit/d37e92600f8bf85f6e9c530137da7bf4492b3c57))

## [1.8.5](https://github.com/mittwald/terraform-provider-mittwald/compare/v1.8.4...v1.8.5) (2026-06-19)


### Bug Fixes

* **cronjob:** stop adding spurious quotes to command parameters (Fixes [#354](https://github.com/mittwald/terraform-provider-mittwald/issues/354)) ([#403](https://github.com/mittwald/terraform-provider-mittwald/issues/403)) ([13fcf65](https://github.com/mittwald/terraform-provider-mittwald/commit/13fcf6588bed5b408acf40ab3820e030b41f9d65))
* **release:** release dependency updates as patch releases ([bb1e119](https://github.com/mittwald/terraform-provider-mittwald/commit/bb1e1197bf23458f367e6528680b994a3dc07d03))

## [1.8.4](https://github.com/mittwald/terraform-provider-mittwald/compare/v1.8.3...v1.8.4) (2026-05-05)


### Bug Fixes

* **container_registry:** handle null credentials in container registry create request ([#381](https://github.com/mittwald/terraform-provider-mittwald/issues/381)) ([832935c](https://github.com/mittwald/terraform-provider-mittwald/commit/832935c8dfd26c88bd7b8a7dacbf9995d88e6eed))

## [1.8.2](https://github.com/mittwald/terraform-provider-mittwald/compare/v1.8.1...v1.8.2) (2026-03-20)


### Bug Fixes

* **article:** handle null filter and select objects ([#357](https://github.com/mittwald/terraform-provider-mittwald/issues/357)) ([477b84f](https://github.com/mittwald/terraform-provider-mittwald/commit/477b84fb77e4b7ab559f3faeb59a578643a71184))

## [1.8.1](https://github.com/mittwald/terraform-provider-mittwald/compare/v1.8.0...v1.8.1) (2026-03-19)


### Bug Fixes

* **ai_api_key:** allow unknown customer_id and/or project_id ([#356](https://github.com/mittwald/terraform-provider-mittwald/issues/356)) ([bdcb0e7](https://github.com/mittwald/terraform-provider-mittwald/commit/bdcb0e75e35ede570e6e382bb233863a2ad8cc5e))

# [1.8.0](https://github.com/mittwald/terraform-provider-mittwald/compare/v1.7.2...v1.8.0) (2026-03-06)


### Features

* **tls_certificate:** add `mittwald_tls_certificate` resource ([#343](https://github.com/mittwald/terraform-provider-mittwald/issues/343)) ([e9f1b81](https://github.com/mittwald/terraform-provider-mittwald/commit/e9f1b81e88271255d83e8a874447e827c35c57ca)), closes [#340_](https://github.com/mittwald/terraform-provider-mittwald/issues/340_) [mittwald/terraform-provider-mittwald#342](https://github.com/mittwald/terraform-provider-mittwald/issues/342)

## [1.7.2](https://github.com/mittwald/terraform-provider-mittwald/compare/v1.7.1...v1.7.2) (2026-03-05)


### Bug Fixes

* **project:** poll for default IPs after project creation ([#341](https://github.com/mittwald/terraform-provider-mittwald/issues/341)) ([f4024a0](https://github.com/mittwald/terraform-provider-mittwald/commit/f4024a08106728fa846417c8f1b109bb8fc8f2a3)), closes [#339](https://github.com/mittwald/terraform-provider-mittwald/issues/339)

## [1.7.1](https://github.com/mittwald/terraform-provider-mittwald/compare/v1.7.0...v1.7.1) (2026-02-23)


### Bug Fixes

* **container_stack:** fix memory limit validator to match Docker Compose specification ([#331](https://github.com/mittwald/terraform-provider-mittwald/issues/331)) ([e6bea08](https://github.com/mittwald/terraform-provider-mittwald/commit/e6bea081cf0eb0da6fbbf8468652be6fe9a91386)), closes [mittwald/terraform-provider-mittwald#319](https://github.com/mittwald/terraform-provider-mittwald/issues/319) [mittwald/terraform-provider-mittwald#329](https://github.com/mittwald/terraform-provider-mittwald/issues/329)

# [1.7.0](https://github.com/mittwald/terraform-provider-mittwald/compare/v1.6.0...v1.7.0) (2026-02-19)


### Bug Fixes

* **container_stack:** use plan volumes for disregardUnknown check ([#324](https://github.com/mittwald/terraform-provider-mittwald/issues/324)) ([180ba7a](https://github.com/mittwald/terraform-provider-mittwald/commit/180ba7a202089d7f2184f0f4f814b8de87994ac0))
* **mysql_database:** fix Update to correctly read state and persist changes ([#322](https://github.com/mittwald/terraform-provider-mittwald/issues/322)) ([f404a08](https://github.com/mittwald/terraform-provider-mittwald/commit/f404a08eecf7c74109c1b2f0f9a6615bddd00462))
* **ux:** prevent inadvertent usage of short IDs where full UUIDs are expected ([#327](https://github.com/mittwald/terraform-provider-mittwald/issues/327)) ([e672c36](https://github.com/mittwald/terraform-provider-mittwald/commit/e672c363e722dcb60984d6b65d0e6bc591f17f32)), closes [mittwald/terraform-provider-mittwald#276](https://github.com/mittwald/terraform-provider-mittwald/issues/276) [mittwald/terraform-provider-mittwald#291](https://github.com/mittwald/terraform-provider-mittwald/issues/291)


### Features

* **ssh_user:** add mittwald_ssh_user resource and read_ssh_publickey function ([#323](https://github.com/mittwald/terraform-provider-mittwald/issues/323)) ([c44a6e9](https://github.com/mittwald/terraform-provider-mittwald/commit/c44a6e99af898e2ed8823828cb9aeebc2afb7397)), closes [#286](https://github.com/mittwald/terraform-provider-mittwald/issues/286)

# [1.6.0](https://github.com/mittwald/terraform-provider-mittwald/compare/v1.5.3...v1.6.0) (2026-02-18)


### Features

* **ai:** add resources for AI hosting ([#296](https://github.com/mittwald/terraform-provider-mittwald/issues/296)) ([0284847](https://github.com/mittwald/terraform-provider-mittwald/commit/0284847f873179d238d7de6310b360f2e196a2c8))
* **article:** create mittwald_article data source ([#295](https://github.com/mittwald/terraform-provider-mittwald/issues/295)) ([b5973d6](https://github.com/mittwald/terraform-provider-mittwald/commit/b5973d61d8d45cb745751688c888fb04b7f34510))
* **container_stack:** add CPU and memory limits support ([#320](https://github.com/mittwald/terraform-provider-mittwald/issues/320)) ([3b1c276](https://github.com/mittwald/terraform-provider-mittwald/commit/3b1c276f837410f0b16a544afc9fce777c04fcd5)), closes [mittwald/terraform-provider-mittwald#319](https://github.com/mittwald/terraform-provider-mittwald/issues/319)
