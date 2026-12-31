# Changelog

## [2.0.0](https://github.com/chenwei791129/docker-godaddy-ddns/compare/v1.0.5...v2.0.0) (2026-12-31)


### ⚠ BREAKING CHANGES

* remove deprecated scheduling, hook variable and image alias
* migrate DNS updates to GoDaddy Domains v3 and require a PAT ([#25](https://github.com/chenwei791129/docker-godaddy-ddns/issues/25))

### Features

* migrate DNS updates to GoDaddy Domains v3 and require a PAT ([#25](https://github.com/chenwei791129/docker-godaddy-ddns/issues/25)) ([5373b88](https://github.com/chenwei791129/docker-godaddy-ddns/commit/5373b88ee07a2ee2d74e632017d7a194edaf893c))
* remove deprecated scheduling, hook variable and image alias ([b6b8231](https://github.com/chenwei791129/docker-godaddy-ddns/commit/b6b823143e26477f796305d03c34912fe062ef66))


### Bug Fixes

* **deps:** bump alpine from 3.25.0 to 3.25.1 ([#23](https://github.com/chenwei791129/docker-godaddy-ddns/issues/23)) ([e7eacd6](https://github.com/chenwei791129/docker-godaddy-ddns/commit/e7eacd65d584b295d03de364bd402ad72d76c7a9))

## [1.0.5](https://github.com/chenwei791129/docker-godaddy-ddns/compare/v1.0.4...v1.0.5) (2026-12-15)


### Bug Fixes

* **deps:** bump alpine from 3.24.4 to 3.25.0 ([#18](https://github.com/chenwei791129/docker-godaddy-ddns/issues/18)) ([c4fda2d](https://github.com/chenwei791129/docker-godaddy-ddns/commit/c4fda2d1b8a42b518651aa884e87efdab800400b))
* **deps:** bump golang from 1.27.4-alpine to 1.27.5-alpine ([#22](https://github.com/chenwei791129/docker-godaddy-ddns/issues/22)) ([acf633b](https://github.com/chenwei791129/docker-godaddy-ddns/commit/acf633b7dec9c0e7a1ae669627a7d0298d2d242f))

## [1.0.4](https://github.com/chenwei791129/docker-godaddy-ddns/compare/v1.0.3...v1.0.4) (2026-12-09)


### Bug Fixes

* require patched Alpine runtime packages ([#19](https://github.com/chenwei791129/docker-godaddy-ddns/issues/19)) ([bf51f78](https://github.com/chenwei791129/docker-godaddy-ddns/commit/bf51f788ca9e9e87a8e7e0232d0bbdb8eadade6d))

## [1.0.3](https://github.com/chenwei791129/docker-godaddy-ddns/compare/v1.0.2...v1.0.3) (2026-11-23)


### Bug Fixes

* **deps:** bump golang from 1.27.3-alpine to 1.27.4-alpine ([#16](https://github.com/chenwei791129/docker-godaddy-ddns/issues/16)) ([ceeff60](https://github.com/chenwei791129/docker-godaddy-ddns/commit/ceeff608867eb4509cf43d0e35a8d9c4ef4b7f8c))

## [1.0.2](https://github.com/chenwei791129/docker-godaddy-ddns/compare/v1.0.1...v1.0.2) (2026-11-16)


### Bug Fixes

* **deps:** bump alpine from 3.24.3 to 3.24.4 ([#14](https://github.com/chenwei791129/docker-godaddy-ddns/issues/14)) ([620fae3](https://github.com/chenwei791129/docker-godaddy-ddns/commit/620fae384ff3af9fffa825e36109bcc9ea3d55a5))

## [1.0.1](https://github.com/chenwei791129/docker-godaddy-ddns/compare/v1.0.0...v1.0.1) (2026-10-26)


### Bug Fixes

* **deps:** bump alpine from 3.24.2 to 3.24.3 ([#11](https://github.com/chenwei791129/docker-godaddy-ddns/issues/11)) ([4aa6828](https://github.com/chenwei791129/docker-godaddy-ddns/commit/4aa68284e40e9807803aa2b41682aac91829a7f2))
* **deps:** bump golang from 1.27.2-alpine to 1.27.3-alpine ([#12](https://github.com/chenwei791129/docker-godaddy-ddns/issues/12)) ([290f188](https://github.com/chenwei791129/docker-godaddy-ddns/commit/290f18822e2f3fe36d47e2a3560bb503ad385f16))

## 1.0.0 (2026-10-19)


### Features

* rewrite the updater in Go with personal access token support ([f3de436](https://github.com/chenwei791129/docker-godaddy-ddns/commit/f3de4364f5524b361a05df6c8c5636adbdbd8902))
