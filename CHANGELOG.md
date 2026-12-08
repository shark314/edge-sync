# Changelog

## [0.4.0](https://github.com/shark314/edge-sync/compare/v0.3.0...v0.4.0) (2026-12-08)


### Features

* **conflict:** apply field merge, LWW, and manual review ([bc57b4d](https://github.com/shark314/edge-sync/commit/bc57b4ddea6bc7697d9663a681b228d3621ff02d61c6ce54d891c18b16683614)), closes [#4](https://github.com/shark314/edge-sync/issues/4)
* **syncengine:** add the pure sync step ([af86ee0](https://github.com/shark314/edge-sync/commit/af86ee0ee317d97a04653ca7ec5e0f13e47b011b3f3fc5e1dd4c442b496622ea))
* **syncengine:** add the pure sync step ([41caafa](https://github.com/shark314/edge-sync/commit/41caafa24902c81b578f359878169b2621cf96a8a64b0c85f9559ea0de7ea2da)), closes [#4](https://github.com/shark314/edge-sync/issues/4)
* **transport:** add a checkpointed in-process link ([6b82681](https://github.com/shark314/edge-sync/commit/6b82681c5177e3e4033e86848dc5864bb5cf61e00d9d50499c2a77278287b127)), closes [#4](https://github.com/shark314/edge-sync/issues/4)

## [0.3.0](https://github.com/shark314/edge-sync/compare/v0.2.0...v0.3.0) (2026-12-08)


### Features

* **sdk:** record an event in the caller's transaction ([7bdd906](https://github.com/shark314/edge-sync/commit/7bdd906745125eb0e5f402b3d16536ed1733fc547a19add27099779ee98f88db)), closes [#3](https://github.com/shark314/edge-sync/issues/3)
* **store:** add the SQLite sync tables ([1794cc2](https://github.com/shark314/edge-sync/commit/1794cc237b15b3df09d24c73a4da9cc37ec2393d23c0437403307c5399873849))
* **store:** add the SQLite sync tables ([1f0f14f](https://github.com/shark314/edge-sync/commit/1f0f14f201e915dd612608f2879e24fdcd7c2a8c5472b1454d712b7276f47329)), closes [#3](https://github.com/shark314/edge-sync/issues/3)

## [0.2.0](https://github.com/shark314/edge-sync/compare/v0.1.0...v0.2.0) (2026-12-08)


### Features

* **envelope:** sign and verify canonical events ([cb4d3a9](https://github.com/shark314/edge-sync/commit/cb4d3a96017df012933d3b89f47a35cf9437e95476915fabe9fce591e74ee04b)), closes [#1](https://github.com/shark314/edge-sync/issues/1)
* **hlc:** add a hybrid logical clock ([ed76eb8](https://github.com/shark314/edge-sync/commit/ed76eb85b3b62e48c72a171a6d767676e2556e41f97a9a0d148eac6edbe710f5))
* **hlc:** add a hybrid logical clock ([c585b8d](https://github.com/shark314/edge-sync/commit/c585b8dfd9bd80baabfe8dfab0f24d87e1fc04b443a457730691cd424aa440d6)), closes [#1](https://github.com/shark314/edge-sync/issues/1)
* **id:** add node ids and UUIDv7 event ids ([b01b787](https://github.com/shark314/edge-sync/commit/b01b7875108eddfa458afc5caa7cd48a49beb06e243d229973cfdcce37448419)), closes [#1](https://github.com/shark314/edge-sync/issues/1)
* **vv:** compare version vectors ([0eeb69c](https://github.com/shark314/edge-sync/commit/0eeb69c4ae3e83415ba1e2282a5d14c9fd0812a9256277ba3440c7043d87a594)), closes [#1](https://github.com/shark314/edge-sync/issues/1)
