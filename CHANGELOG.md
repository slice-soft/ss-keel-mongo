# Changelog

## [1.10.1](https://github.com/slice-soft/ss-keel-mongo/compare/v1.10.0...v1.10.1) (2026-12-05)


### Bug Fixes

* **deps:** require ss-keel-core v0.17.0 ([#42](https://github.com/slice-soft/ss-keel-mongo/issues/42)) ([03daa2a](https://github.com/slice-soft/ss-keel-mongo/commit/03daa2ad1387c3b3892212e046255c1a0c90040a))

## [1.10.0](https://github.com/slice-soft/ss-keel-mongo/compare/v1.9.1...v1.10.0) (2026-11-30)


### Features

* require Go 1.26 ([#40](https://github.com/slice-soft/ss-keel-mongo/issues/40)) ([439bb29](https://github.com/slice-soft/ss-keel-mongo/commit/439bb292b0a9ac9b3da19509229ad2a49a6aa4c0))

## [1.9.1](https://github.com/slice-soft/ss-keel-mongo/compare/v1.9.0...v1.9.1) (2026-11-30)


### Bug Fixes

* Create and Update fill EntityBase ([#38](https://github.com/slice-soft/ss-keel-mongo/issues/38)) ([828adf6](https://github.com/slice-soft/ss-keel-mongo/commit/828adf6b90c9b6569944597af831dd4b888df2ca))

## [1.9.0](https://github.com/slice-soft/ss-keel-mongo/compare/v1.8.0...v1.9.0) (2026-11-30)


### Features

* FindPage paginates a filtered query ([#36](https://github.com/slice-soft/ss-keel-mongo/issues/36)) ([67d065f](https://github.com/slice-soft/ss-keel-mongo/commit/67d065fc892ed5da0949d99856967e9eefa7b3d1))

## [1.8.0](https://github.com/slice-soft/ss-keel-mongo/compare/v1.7.1...v1.8.0) (2026-11-28)


### Features

* OpenTelemetry span per command ([#34](https://github.com/slice-soft/ss-keel-mongo/issues/34)) ([7470d2f](https://github.com/slice-soft/ss-keel-mongo/commit/7470d2f9184cd4bccf82dbb38a4acf50f15377bf))

## [1.7.1](https://github.com/slice-soft/ss-keel-mongo/compare/v1.7.0...v1.7.1) (2026-05-08)


### Bug Fixes

* update logger type in setupMongo function for consistency ([#31](https://github.com/slice-soft/ss-keel-mongo/issues/31)) ([2a763f3](https://github.com/slice-soft/ss-keel-mongo/commit/2a763f3cfba55b6405367da414e3dd973e438048))

## [1.7.0](https://github.com/slice-soft/ss-keel-mongo/compare/v1.6.0...v1.7.0) (2026-04-22)


### Features

* add MongoDB setup and configuration steps to keel-addon.json ([#26](https://github.com/slice-soft/ss-keel-mongo/issues/26)) ([b2348e3](https://github.com/slice-soft/ss-keel-mongo/commit/b2348e3010b718c82f8e41a5be293dda5ce605bb))

## [1.6.0](https://github.com/slice-soft/ss-keel-mongo/compare/v1.5.1...v1.6.0) (2026-03-25)


### Features

* update MongoDB configuration and environment variables for improved flexibility ([#23](https://github.com/slice-soft/ss-keel-mongo/issues/23)) ([238bee9](https://github.com/slice-soft/ss-keel-mongo/commit/238bee963b94975f2c322c2dedf4f800b564c998))

## [1.5.1](https://github.com/slice-soft/ss-keel-mongo/compare/v1.5.0...v1.5.1) (2026-03-25)


### Bug Fixes

* Update ss-keel-core dependency to v0.10.0 in go.mod and go.sum ([#21](https://github.com/slice-soft/ss-keel-mongo/issues/21)) ([0ed38fa](https://github.com/slice-soft/ss-keel-mongo/commit/0ed38fa786009c6f7dfe297b9b7ca5e982d1bbf0))

## [1.5.0](https://github.com/slice-soft/ss-keel-mongo/compare/v1.4.2...v1.5.0) (2026-03-25)


### Features

* implement MongoDB client as a debuggable addon with event monitoring ([#19](https://github.com/slice-soft/ss-keel-mongo/issues/19)) ([565cda0](https://github.com/slice-soft/ss-keel-mongo/commit/565cda093d9545df0eba0931d00f9b908ccfa220))

## [1.4.2](https://github.com/slice-soft/ss-keel-mongo/compare/v1.4.1...v1.4.2) (2026-03-17)


### Bug Fixes

* update Patch method to strip ID field from update document and add tests ([#16](https://github.com/slice-soft/ss-keel-mongo/issues/16)) ([49658a1](https://github.com/slice-soft/ss-keel-mongo/commit/49658a1a731f9bfa20f47a44158c5bc0bd15a00c))

## [1.4.1](https://github.com/slice-soft/ss-keel-mongo/compare/v1.4.0...v1.4.1) (2026-03-17)


### Bug Fixes

* remove object id hex ([#12](https://github.com/slice-soft/ss-keel-mongo/issues/12)) ([59ea70e](https://github.com/slice-soft/ss-keel-mongo/commit/59ea70e54114844c862c3d12455fd4d1f6c9ba2a))

## [1.4.0](https://github.com/slice-soft/ss-keel-mongo/compare/v1.3.0...v1.4.0) (2026-03-16)


### Features

* add UUID generation to EntityBase OnCreate method and enhance tests ([#9](https://github.com/slice-soft/ss-keel-mongo/issues/9)) ([17c24c4](https://github.com/slice-soft/ss-keel-mongo/commit/17c24c40c67ef53d8876e33dc587e8437f2d3f11))

## [1.3.0](https://github.com/slice-soft/ss-keel-mongo/compare/v1.2.0...v1.3.0) (2026-03-15)


### Features

* enhance MongoDB support with setup function and partial update method ([#7](https://github.com/slice-soft/ss-keel-mongo/issues/7)) ([e8f6d93](https://github.com/slice-soft/ss-keel-mongo/commit/e8f6d93fbdaf81e4287eee33fefd9f1e5031b73e))

## [1.2.0](https://github.com/slice-soft/ss-keel-mongo/compare/v1.1.0...v1.2.0) (2026-03-12)


### Features

* implement EntityBase with OnCreate and OnUpdate methods ([#5](https://github.com/slice-soft/ss-keel-mongo/issues/5)) ([443ba7c](https://github.com/slice-soft/ss-keel-mongo/commit/443ba7ce1b2faa335ef69eb3eab956fba164d5ab))

## [1.1.0](https://github.com/slice-soft/ss-keel-mongo/compare/v1.0.0...v1.1.0) (2026-03-09)


### Features

* add mongo addon ([#3](https://github.com/slice-soft/ss-keel-mongo/issues/3)) ([8a0e611](https://github.com/slice-soft/ss-keel-mongo/commit/8a0e611b69b705cf7447058b5380c2c71c4be91d))

## 1.0.0 (2026-03-08)


### Features

* add health checker, logger interface, and repository implementation ([#1](https://github.com/slice-soft/ss-keel-mongo/issues/1)) ([9a907f6](https://github.com/slice-soft/ss-keel-mongo/commit/9a907f6eaaeb55384dff4ae7d1bfd8b2aefe5c9c))
