
<a name="HEAD"></a>
## [HEAD](https://github.com/xoctopus/sqlx/compare/v0.4.9-rc3...HEAD)

> 2026-12-31

### Refactor

* **sqltime:** read time.Local directly instead of caching global timezone


<a name="v0.4.9-rc3"></a>
## [v0.4.9-rc3](https://github.com/xoctopus/sqlx/compare/v0.4.9-rc2...v0.4.9-rc3)

> 2026-12-31

### Feat

* **devpkg:** make model CRUD generation opt-in via +genx:model=crud


<a name="v0.4.9-rc2"></a>
## [v0.4.9-rc2](https://github.com/xoctopus/sqlx/compare/v0.4.9-rc1...v0.4.9-rc2)

> 2026-12-31

### Feat

* **devpkg:** best-effort backfill of auto-generated primary key in Create

### Fix

* **types:** always refresh UpdatedAt in MarkModifiedAt


<a name="v0.4.9-rc1"></a>
## [v0.4.9-rc1](https://github.com/xoctopus/sqlx/compare/v0.4.8...v0.4.9-rc1)

> 2026-12-31

### Fix

* **adaptor:** enforce clientFoundRows and interpolateParams for mysql and tidb
* **adaptor:** redact DSN credentials and harden auto-create database
* **builder:** handle empty In/NotIn and guard empty Where on Update/Delete
* **diff:** preserve index column order and detect uniqueness/column changes


<a name="v0.4.8"></a>
## [v0.4.8](https://github.com/xoctopus/sqlx/compare/v0.4.7...v0.4.8)

> 2026-12-30

### Fix

* **migrator:** skip empty sql_meta INSERT statements


<a name="v0.4.7"></a>
## [v0.4.7](https://github.com/xoctopus/sqlx/compare/v0.4.6...v0.4.7)

> 2026-12-30

### Feat

* **tidb:** add dedicated tidb adaptor, dialect, and hack test setup

### Fix

* **adaptor:** normalize column defaults and fix mysql/tidb diff drift
* **adaptor:** invoke errWrapper on Exec/Query/Commit and wrap conflict errors


<a name="v0.4.6"></a>
## [v0.4.6](https://github.com/xoctopus/sqlx/compare/v0.4.5...v0.4.6)

> 2026-12-13

### Feat

* **def:** forbid conflicting autoincr and autorand tags
* **types:** refine ID/Serial, add Random pk
* **types:** decimal JSON and OpenAPI for ULID

### Refactor

* **builder:** export Addition enums
* **deps:** migrate logx to github.com/xoctopus/x/logx


<a name="v0.4.5"></a>
## [v0.4.5](https://github.com/xoctopus/sqlx/compare/v0.4.4...v0.4.5)

> 2026-10-08

### Chore

* unexport TElement
* code formating
* **deps:** bump github.com/xoctopus/genx from 0.3.8 to 0.3.9
* **deps:** bump github.com/go-sql-driver/mysql from 1.10.0 to 1.10.1
* **deps:** bump modernc.org/sqlite from 1.57.0 to 1.58.0
* **deps:** bump github.com/xoctopus/x from 0.5.8 to 0.5.9
* **deps:** bump github.com/xoctopus/logx from 0.3.8 to 0.3.9

### Fix

* **types:** treat empty string as empty ArrayAsList in ParseArrayAsList


<a name="v0.4.4"></a>
## [v0.4.4](https://github.com/xoctopus/sqlx/compare/v0.4.3...v0.4.4)

> 2026-09-05

### Ci

* update ci scripts

### Docs

* **skills:** fix sqlx SKILL.md frontmatter


<a name="v0.4.3"></a>
## [v0.4.3](https://github.com/xoctopus/sqlx/compare/v0.4.2...v0.4.3)

> 2026-08-28

### Chore

* bump Go to 1.27.0
* **deps:** bump modernc.org/sqlite from 1.55.0 to 1.56.0 ([#47](https://github.com/xoctopus/sqlx/issues/47))


<a name="v0.4.2"></a>
## [v0.4.2](https://github.com/xoctopus/sqlx/compare/v0.4.1-rc0...v0.4.2)

> 2026-08-20


<a name="v0.4.1-rc0"></a>
## [v0.4.1-rc0](https://github.com/xoctopus/sqlx/compare/v0.4.1...v0.4.1-rc0)

> 2026-08-19

### Fix

* **types:** handle empty data in ArrayAsList.UnmarshalText


<a name="v0.4.1"></a>
## [v0.4.1](https://github.com/xoctopus/sqlx/compare/v0.4.0...v0.4.1)

> 2026-08-17


<a name="v0.4.0"></a>
## [v0.4.0](https://github.com/xoctopus/sqlx/compare/v0.3.9...v0.4.0)

> 2026-08-17

### Chore

* order modules

### Feat

* **mysql:** register temporary tidb scheme alias


<a name="v0.3.9"></a>
## [v0.3.9](https://github.com/xoctopus/sqlx/compare/v0.3.8...v0.3.9)

> 2026-08-07

### Feat

* **types:** add ULID and fixed width/precision descriptors


<a name="v0.3.8"></a>
## [v0.3.8](https://github.com/xoctopus/sqlx/compare/v0.3.7...v0.3.8)

> 2026-08-04

### Fix

* **types:** AsDecimal


<a name="v0.3.7"></a>
## [v0.3.7](https://github.com/xoctopus/sqlx/compare/v0.3.6...v0.3.7)

> 2026-08-04

### Chore

* more comments and unit testing
* regen

### Doc

* add skills and more documents


<a name="v0.3.6"></a>
## [v0.3.6](https://github.com/xoctopus/sqlx/compare/v0.3.5...v0.3.6)

> 2026-07-30

### Build

* add skill-install

### Chore

* **deps:** bump modernc.org/sqlite from 1.54.0 to 1.55.0 ([#44](https://github.com/xoctopus/sqlx/issues/44))
* **deps:** bump github.com/xoctopus/typx from 0.4.4 to 0.4.5 ([#42](https://github.com/xoctopus/sqlx/issues/42))
* **deps:** bump github.com/xoctopus/logx from 0.3.2 to 0.3.5 ([#41](https://github.com/xoctopus/sqlx/issues/41))

### Ci

* update ci.yml

### Doc

* add code comments
* update CHANGELOG and README

### Refact

* **devpkg:** redefine generator directive and annotations

### Test

* add unit test
* **errors:** add unit test
* **types:** add unit test


<a name="v0.3.5"></a>
## [v0.3.5](https://github.com/xoctopus/sqlx/compare/v0.3.4...v0.3.5)

> 2026-07-23

### Fix

* generator version


<a name="v0.3.4"></a>
## [v0.3.4](https://github.com/xoctopus/sqlx/compare/v0.3.3...v0.3.4)

> 2026-07-23

### Fix

* safe meta fields


<a name="v0.3.3"></a>
## [v0.3.3](https://github.com/xoctopus/sqlx/compare/v0.3.2...v0.3.3)

> 2026-07-23

### Chore

* generator version and exported


<a name="v0.3.2"></a>
## [v0.3.2](https://github.com/xoctopus/sqlx/compare/v0.3.1...v0.3.2)

> 2026-07-20

### Chore

* remove ptrx.Ptr dependency
* **deps:** bump lint actions
* **deps:** bump codecov/codecov-action from 5 to 6
* **deps:** bump dependencies


<a name="v0.3.1"></a>
## [v0.3.1](https://github.com/xoctopus/sqlx/compare/v0.3.1-rc6...v0.3.1)

> 2026-07-17

### Feat

* enhance logging interpolation and introduce migrator models


<a name="v0.3.1-rc6"></a>
## [v0.3.1-rc6](https://github.com/xoctopus/sqlx/compare/v0.3.1-rc5...v0.3.1-rc6)

> 2026-06-29

### Test

* fix unit testing


<a name="v0.3.1-rc5"></a>
## [v0.3.1-rc5](https://github.com/xoctopus/sqlx/compare/v0.3.1-rc4...v0.3.1-rc5)

> 2026-06-29

### Feat

* **session:** remove ExecutorX tx check in each Query and Exec

### Fix

* **adaptor:** interpolator for mysql


<a name="v0.3.1-rc4"></a>
## [v0.3.1-rc4](https://github.com/xoctopus/sqlx/compare/v0.3.1-rc3...v0.3.1-rc4)

> 2026-06-26

### Feat

* **builder:** tuple mode for insertion and non-tuple mode for updation


<a name="v0.3.1-rc3"></a>
## [v0.3.1-rc3](https://github.com/xoctopus/sqlx/compare/v0.3.1-rc2...v0.3.1-rc3)

> 2026-06-25

### Feat

* **session:** QueryAndScan with ExecutorX


<a name="v0.3.1-rc2"></a>
## [v0.3.1-rc2](https://github.com/xoctopus/sqlx/compare/v0.3.1-rc1...v0.3.1-rc2)

> 2026-06-15

### Feat

* **devpkg:** gen tag mapping for models with db json and name tag


<a name="v0.3.1-rc1"></a>
## [v0.3.1-rc1](https://github.com/xoctopus/sqlx/compare/v0.3.0...v0.3.1-rc1)

> 2026-06-15

### Feat

* **devpkg:** gen tag mapping for models


<a name="v0.3.0"></a>
## [v0.3.0](https://github.com/xoctopus/sqlx/compare/v0.2.9...v0.3.0)

> 2026-06-15

### Chore

* code formating


<a name="v0.2.9"></a>
## [v0.2.9](https://github.com/xoctopus/sqlx/compare/v0.2.9-rc4...v0.2.9)

> 2026-06-15

### Feat

* session.ExecutorFor for tx context


<a name="v0.2.9-rc4"></a>
## [v0.2.9-rc4](https://github.com/xoctopus/sqlx/compare/v0.2.9-rc3...v0.2.9-rc4)

> 2026-06-13

### Feat

* optimize session


<a name="v0.2.9-rc3"></a>
## [v0.2.9-rc3](https://github.com/xoctopus/sqlx/compare/v0.2.9-rc2...v0.2.9-rc3)

> 2026-06-13

### Feat

* generate WithSchema Schema


<a name="v0.2.9-rc2"></a>
## [v0.2.9-rc2](https://github.com/xoctopus/sqlx/compare/v0.2.9-rc1...v0.2.9-rc2)

> 2026-06-13

### Fix

* **devpkg:** session from modeled


<a name="v0.2.9-rc1"></a>
## [v0.2.9-rc1](https://github.com/xoctopus/sqlx/compare/v0.2.8...v0.2.9-rc1)

> 2026-06-13

### Feat

* **devpkg:** gen WithSchema Schema


<a name="v0.2.8"></a>
## [v0.2.8](https://github.com/xoctopus/sqlx/compare/v0.2.8-rc6...v0.2.8)

> 2026-06-12

### Feat

* **devpkg:** gen Count method


<a name="v0.2.8-rc6"></a>
## [v0.2.8-rc6](https://github.com/xoctopus/sqlx/compare/v0.2.8-rc5...v0.2.8-rc6)

> 2026-06-07

### Feat

* decimal type with OpenAPISchemaType and OpenAPISchemaFormat


<a name="v0.2.8-rc5"></a>
## [v0.2.8-rc5](https://github.com/xoctopus/sqlx/compare/v0.2.8-rc4...v0.2.8-rc5)

> 2026-06-07

### Feat

* boolean type with OpenAPISchemaType


<a name="v0.2.8-rc4"></a>
## [v0.2.8-rc4](https://github.com/xoctopus/sqlx/compare/v0.2.8-rc3...v0.2.8-rc4)

> 2026-06-07

### Doc

* generate doc for sql types


<a name="v0.2.8-rc3"></a>
## [v0.2.8-rc3](https://github.com/xoctopus/sqlx/compare/v0.2.8-rc2...v0.2.8-rc3)

> 2026-06-03

### Feat

* generate basic curd for model


<a name="v0.2.8-rc2"></a>
## [v0.2.8-rc2](https://github.com/xoctopus/sqlx/compare/v0.2.8-rc1...v0.2.8-rc2)

> 2026-06-03

### Fix

* specify db tag parsing options


<a name="v0.2.8-rc1"></a>
## [v0.2.8-rc1](https://github.com/xoctopus/sqlx/compare/v0.2.7...v0.2.8-rc1)

> 2026-06-03

### Fix

* strict order ex


<a name="v0.2.7"></a>
## [v0.2.7](https://github.com/xoctopus/sqlx/compare/v0.2.6...v0.2.7)

> 2026-04-24

### Feat

* **builder:** add MatchPrefix, MatchSuffix, Match to avoid ambiguity


<a name="v0.2.6"></a>
## [v0.2.6](https://github.com/xoctopus/sqlx/compare/v0.2.5...v0.2.6)

> 2026-03-17

### Chore

* go fix for mordernization
* **deps:** bump genx to v0.2.1

### Doc

* update CHANGELOG


<a name="v0.2.5"></a>
## [v0.2.5](https://github.com/xoctopus/sqlx/compare/v0.2.4...v0.2.5)

> 2026-03-11

### Feat

* **helper:** add CVsForInsertion


<a name="v0.2.4"></a>
## [v0.2.4](https://github.com/xoctopus/sqlx/compare/v0.2.3...v0.2.4)

> 2026-03-11

### Feat

* **helper:** add QueryAndScan


<a name="v0.2.3"></a>
## [v0.2.3](https://github.com/xoctopus/sqlx/compare/v0.2.2...v0.2.3)

> 2026-03-10

### Chore

* use runtime doc as column comment
* **deps:** bump filippo.io/edwards25519 to v1.1.1

### Fix

* reordered go.mod

### Test

* fix example testing


<a name="v0.2.2"></a>
## [v0.2.2](https://github.com/xoctopus/sqlx/compare/v0.2.1...v0.2.2)

> 2026-03-10

### Chore

* add comments for column parse
* clean code

### Ci

* update Makefile

### Feat

* session name uniqueness


<a name="v0.2.1"></a>
## [v0.2.1](https://github.com/xoctopus/sqlx/compare/v0.2.0...v0.2.1)

> 2026-03-09

### Chore

* add drivers for pg and sqlite

### Doc

* update CHANGELOG
* update CHANGELOG

### Feat

* **session:** session and adaptor with underlying sql.DB


<a name="v0.2.0"></a>
## [v0.2.0](https://github.com/xoctopus/sqlx/compare/v0.1.27...v0.2.0)

> 2026-03-08

### Chore

* **deps:** bump xoctopus/{x,genx,pkgx,typx} to latest


<a name="v0.1.27"></a>
## [v0.1.27](https://github.com/xoctopus/sqlx/compare/v0.1.26...v0.1.27)

> 2026-03-06

### Fix

* fix confused column diff from catalog and user define


<a name="v0.1.26"></a>
## [v0.1.26](https://github.com/xoctopus/sqlx/compare/v0.1.25...v0.1.26)

> 2026-02-02

### Chore

* missing adaptor error


<a name="v0.1.25"></a>
## [v0.1.25](https://github.com/xoctopus/sqlx/compare/v0.1.24...v0.1.25)

> 2026-01-30

### Chore

* **deps:** bump github.com/xoctopus/x from 0.2.11 to 0.2.12 ([#8](https://github.com/xoctopus/sqlx/issues/8))
* **deps:** bump github.com/xoctopus/logx from 0.1.1 to 0.1.2 ([#9](https://github.com/xoctopus/sqlx/issues/9))
* **deps:** bump github.com/xoctopus/confx from 0.2.18 to 0.2.19 ([#10](https://github.com/xoctopus/sqlx/issues/10))

### Feat

* **migrator:** support migrator output to file


<a name="v0.1.24"></a>
## [v0.1.24](https://github.com/xoctopus/sqlx/compare/v0.1.23...v0.1.24)

> 2026-01-27

### Feat

* **builder:** add ForUpdate/ForShare with modifiers


<a name="v0.1.23"></a>
## [v0.1.23](https://github.com/xoctopus/sqlx/compare/v0.1.22...v0.1.23)

> 2026-01-26

### Feat

* **builder:** add SKIP_LOCKED addition


<a name="v0.1.22"></a>
## [v0.1.22](https://github.com/xoctopus/sqlx/compare/v0.1.21...v0.1.22)

> 2026-01-16

### Feat

* **session:** add endpoint option SetDefault


<a name="v0.1.21"></a>
## [v0.1.21](https://github.com/xoctopus/sqlx/compare/v0.1.20...v0.1.21)

> 2026-01-16

### Fix

* **hack:** add WithSession cleanup


<a name="v0.1.20"></a>
## [v0.1.20](https://github.com/xoctopus/sqlx/compare/v0.1.19...v0.1.20)

> 2026-01-16

### Chore

* **deps:** bump github.com/xoctopus/genx from 0.1.14 to 0.1.16 ([#6](https://github.com/xoctopus/sqlx/issues/6))

### Doc

* update CHANGELOG

### Feat

* **session:** impl endpoint LivenessCheck


<a name="v0.1.19"></a>
## [v0.1.19](https://github.com/xoctopus/sqlx/compare/v0.1.18...v0.1.19)

> 2026-01-15

### Chore

* hacking testing for session injection


<a name="v0.1.18"></a>
## [v0.1.18](https://github.com/xoctopus/sqlx/compare/v0.1.17...v0.1.18)

> 2026-01-15

### Feat

* **session:** use universal endpoint


<a name="v0.1.17"></a>
## [v0.1.17](https://github.com/xoctopus/sqlx/compare/v0.1.16...v0.1.17)

> 2026-01-11

### Chore

* format config and regen
* **deps:** bump codecov/codecov-action from 4 to 5 ([#1](https://github.com/xoctopus/sqlx/issues/1))
* **deps:** bump actions/setup-go from 5 to 6 ([#2](https://github.com/xoctopus/sqlx/issues/2))
* **deps:** bump actions/checkout from 4 to 6 ([#3](https://github.com/xoctopus/sqlx/issues/3))
* **deps:** bump github.com/xoctopus/x from 0.2.10 to 0.2.11 ([#4](https://github.com/xoctopus/sqlx/issues/4))

### Fix

* **adaptor:** check rollback error in tx failure


<a name="v0.1.16"></a>
## [v0.1.16](https://github.com/xoctopus/sqlx/compare/v0.1.15...v0.1.16)

> 2026-01-04

### Chore

* update dependencies


<a name="v0.1.15"></a>
## [v0.1.15](https://github.com/xoctopus/sqlx/compare/v0.1.14...v0.1.15)

> 2026-01-04

### Chore

* update dependencies


<a name="v0.1.14"></a>
## [v0.1.14](https://github.com/xoctopus/sqlx/compare/v0.1.13...v0.1.14)

> 2026-01-04

### Chore

* update dependencies


<a name="v0.1.13"></a>
## [v0.1.13](https://github.com/xoctopus/sqlx/compare/v0.1.12...v0.1.13)

> 2026-01-02

### Feat

* **session:** migrate endpoint


<a name="v0.1.12"></a>
## [v0.1.12](https://github.com/xoctopus/sqlx/compare/v0.0.11...v0.1.12)

> 2025-12-30

### Chore

* add linter and fixing


<a name="v0.0.11"></a>
## [v0.0.11](https://github.com/xoctopus/sqlx/compare/v0.0.10...v0.0.11)

> 2025-12-29

### Fix

* diff column datatype and timestamp default value


<a name="v0.0.10"></a>
## [v0.0.10](https://github.com/xoctopus/sqlx/compare/v0.0.9...v0.0.10)

> 2025-12-28


<a name="v0.0.9"></a>
## [v0.0.9](https://github.com/xoctopus/sqlx/compare/v0.0.8...v0.0.9)

> 2025-12-28

### Fix

* **adaptor:** mysql dsn parser


<a name="v0.0.8"></a>
## [v0.0.8](https://github.com/xoctopus/sqlx/compare/v0.0.7...v0.0.8)

> 2025-12-28


<a name="v0.0.7"></a>
## [v0.0.7](https://github.com/xoctopus/sqlx/compare/v0.0.6...v0.0.7)

> 2025-12-28

### Fix

* **adaptor:** check datatype descriptor


<a name="v0.0.6"></a>
## [v0.0.6](https://github.com/xoctopus/sqlx/compare/v0.0.5...v0.0.6)

> 2025-12-28

### Feat

* **devpkg:** use unsafe exposer for speeding generating


<a name="v0.0.5"></a>
## [v0.0.5](https://github.com/xoctopus/sqlx/compare/v0.0.4...v0.0.5)

> 2025-12-28

### Feat

* **types:** enrich basic types


<a name="v0.0.4"></a>
## [v0.0.4](https://github.com/xoctopus/sqlx/compare/v0.0.3...v0.0.4)

> 2025-12-25

### Fix

* session injections


<a name="v0.0.3"></a>
## [v0.0.3](https://github.com/xoctopus/sqlx/compare/v0.0.2...v0.0.3)

> 2025-12-24

### Feat

* curd operations generate
* **devpkg:** curd generated


<a name="v0.0.2"></a>
## [v0.0.2](https://github.com/xoctopus/sqlx/compare/v0.0.1...v0.0.2)

> 2025-12-15

### Chore

* regen
* regenerated

### Ci

* fix ci-cover with hack_dep cover filter
* fix ci-cover with hack_dep
* ignore testing for hack package

### Feat

* table for testing and hack test checker
* **adaptor:** mysql driver
* **session:** exports

### Fix

* romove column tag context once attr
* make column default option literal; KeyDefine support column name or field name
* **builder:** remove context depends on table scanning
* **devpkg:** remove context depends on table scanning

### Refact

* rename OptionsFieldNames => OptionsNames
* rename OptionsFieldNames => OptionsNames

### Test

* use fixed hack data
* **frag:** unit test


<a name="v0.0.1"></a>
## v0.0.1

> 2025-12-03

### Chore

* bump dependencies and adaption
* bump dependencies
* bump dependencies
* clearify frag APIs

### Ci

* add .github ci flow

### Feat

* table def generator
* table def generator
* sql fragments
* **builder:** mysql-on_duplicate pg-on_conflict
* **builder:** sql builder APIs
* **internal:** sql scanner,driver,adapter; scoped builder; error defines
* **sqltypes:** feat(sqltypes): add fundamental sql types
* **sqltypes:** add fundamental sql types

### Fix

* fix unit tests

