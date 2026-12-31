
<a name="HEAD"></a>
## [HEAD](https://github.com/xoctopus/confx/compare/v0.6.3...HEAD)

> 0001-01-01


<a name="v0.6.3"></a>
## [v0.6.3](https://github.com/xoctopus/confx/compare/v0.6.3-rc3...v0.6.3)

> 2026-12-30

### Chore

* **deps:** switch sfid to x/sfid and bump x to v0.6.3

### Feat

* **confrdb:** add TiDB endpoint support and fix adaptor option hooks


<a name="v0.6.3-rc3"></a>
## [v0.6.3-rc3](https://github.com/xoctopus/confx/compare/v0.6.3-rc2...v0.6.3-rc3)

> 2026-11-13

### Chore

* **deps:** switch logx to x/logx and bump x to v0.6.2


<a name="v0.6.3-rc2"></a>
## [v0.6.3-rc2](https://github.com/xoctopus/confx/compare/v0.6.3-rc1...v0.6.3-rc2)

> 2026-11-13

### Refactor

* **confjwt:** use codex errors and drop auth hooks


<a name="v0.6.3-rc1"></a>
## [v0.6.3-rc1](https://github.com/xoctopus/confx/compare/v0.6.2...v0.6.3-rc1)

> 2026-11-11

### Build

* **deps:** bump go.opentelemetry.io/otel/exporters/prometheus
* **deps:** bump go.opentelemetry.io/otel/exporters/otlp/otlptrace
* **deps:** bump modernc.org/sqlite from 1.55.0 to 1.57.0
* **deps:** bump github.com/xoctopus/sqlx from 0.3.8 to 0.4.2
* **deps:** bump github.com/gorilla/websocket from 1.5.0 to 1.5.3

### Chore

* **deps:** upgrade go 1.27 -> 1.27.3

### Docs

* add project overview and quick start

### Feat

* **confredis:** partition Address query before go-redis ParseURL
* **kg:** cache keys with segment sanitize and Identity-shaped biz

### Fix

* **confotel:** correct child span name and add Int64UpDownCounter


<a name="v0.6.2"></a>
## [v0.6.2](https://github.com/xoctopus/confx/compare/v0.6.1...v0.6.2)

> 2026-10-06

### Fix

* **types:** make Userinfo.Init idempotent after decrypting password


<a name="v0.6.1"></a>
## [v0.6.1](https://github.com/xoctopus/confx/compare/v0.6.0...v0.6.1)

> 2026-10-06

### Chore

* code formating

### Fix

* **confrabbit:** make async publish outlive caller ctx and honor PubTimeout


<a name="v0.6.0"></a>
## [v0.6.0](https://github.com/xoctopus/confx/compare/v0.5.9...v0.6.0)

> 2026-09-05

### Docs

* **skills:** fix appx and kg SKILL.md frontmatter


<a name="v0.5.9"></a>
## [v0.5.9](https://github.com/xoctopus/confx/compare/v0.5.8...v0.5.9)

> 2026-08-28

### Chore

* bump Go to 1.27.0


<a name="v0.5.8"></a>
## [v0.5.8](https://github.com/xoctopus/confx/compare/v0.5.7...v0.5.8)

> 2026-08-23

### Chore

* **deps:** migrate confxxl from schex to concx


<a name="v0.5.7"></a>
## [v0.5.7](https://github.com/xoctopus/confx/compare/v0.5.6...v0.5.7)

> 2026-08-21

### Refactor

* **appx:** split Meta Date into CommitAt and BuildAt


<a name="v0.5.6"></a>
## [v0.5.6](https://github.com/xoctopus/confx/compare/v0.5.5...v0.5.6)

> 2026-08-20

### Chore

* use ulid
* update ci.yml template
* update ci.yml template

### Ci

* update Makefile

### Fix

* **otel:** migrate log attributes to otel/attribute

### Refactor

* **confredis:** build client opts via ParseURL and Option overlay


<a name="v0.5.5"></a>
## [v0.5.5](https://github.com/xoctopus/confx/compare/v0.5.4-rc5...v0.5.5)

> 2026-08-20

### Build

* **deps:** bump github.com/prometheus/client_golang ([#40](https://github.com/xoctopus/confx/issues/40))
* **deps:** bump go.opentelemetry.io/otel/sdk/log from 0.20.0 to 0.21.0 ([#46](https://github.com/xoctopus/confx/issues/46))
* **deps:** bump github.com/go-think/openssl from 1.21.0 to 1.22.0 ([#44](https://github.com/xoctopus/confx/issues/44))
* **deps:** bump go.opentelemetry.io/otel/sdk/metric ([#45](https://github.com/xoctopus/confx/issues/45))
* **deps:** bump github.com/redis/go-redis/v9 from 9.21.0 to 9.22.0 ([#47](https://github.com/xoctopus/confx/issues/47))

### Feat

* **confws:** add configurable WebSocket server


<a name="v0.5.4-rc5"></a>
## [v0.5.4-rc5](https://github.com/xoctopus/confx/compare/v0.5.4-rc4...v0.5.4-rc5)

> 2026-08-19

### Chore

* **hack:** enable TLS for all docker-compose services


<a name="v0.5.4-rc4"></a>
## [v0.5.4-rc4](https://github.com/xoctopus/confx/compare/v0.5.4-rc3...v0.5.4-rc4)

> 2026-08-19

### Feat

* **conflogx:** make buffered log flush interval configurable


<a name="v0.5.4-rc3"></a>
## [v0.5.4-rc3](https://github.com/xoctopus/confx/compare/v0.5.4-rc2...v0.5.4-rc3)

> 2026-08-19

### Feat

* **conflogx:** log stash


<a name="v0.5.4-rc2"></a>
## [v0.5.4-rc2](https://github.com/xoctopus/confx/compare/v0.5.4-rc1...v0.5.4-rc2)

> 2026-08-19

### Feat

* **conflogx:** log stash


<a name="v0.5.4-rc1"></a>
## [v0.5.4-rc1](https://github.com/xoctopus/confx/compare/v0.5.4-rc0...v0.5.4-rc1)

> 2026-08-19

### Chore

* **confredis:** use default tls config


<a name="v0.5.4-rc0"></a>
## [v0.5.4-rc0](https://github.com/xoctopus/confx/compare/v0.5.4...v0.5.4-rc0)

> 2026-08-19


<a name="v0.5.4"></a>
## [v0.5.4](https://github.com/xoctopus/confx/compare/v0.5.3...v0.5.4)

> 2026-08-18

### Doc

* **kg:** add skill and guideline for key generation usage

### Feat

* **kg:** add structured key generator with prefix and audience conventions


<a name="v0.5.3"></a>
## [v0.5.3](https://github.com/xoctopus/confx/compare/v0.5.2...v0.5.3)

> 2026-08-14

### Doc

* update CHANGELOG

### Feat

* **kv:** add Store interface and implement it on confredis.Endpoint


<a name="v0.5.2"></a>
## [v0.5.2](https://github.com/xoctopus/confx/compare/v0.5.1...v0.5.2)

> 2026-08-13

### Feat

* **appx:** add PreInit and clarify lifecycle hooks


<a name="v0.5.1"></a>
## [v0.5.1](https://github.com/xoctopus/confx/compare/v0.5.0...v0.5.1)

> 2026-08-12

### Doc

* update CHANGELOG

### Feat

* **conflogx:** log config entry


<a name="v0.5.0"></a>
## [v0.5.0](https://github.com/xoctopus/confx/compare/v0.4.9...v0.5.0)

> 2026-08-12

### Feat

* **appx:** components initializing and context injecting and make confxxx Injectable


<a name="v0.4.9"></a>
## [v0.4.9](https://github.com/xoctopus/confx/compare/v0.4.8...v0.4.9)

> 2026-08-05

### Build

* **deps:** bump github.com/apache/pulsar-client-go ([#39](https://github.com/xoctopus/confx/issues/39))
* **deps:** bump github.com/prometheus/client_golang ([#38](https://github.com/xoctopus/confx/issues/38))
* **deps:** bump github.com/rabbitmq/amqp091-go from 1.12.0 to 1.13.0 ([#37](https://github.com/xoctopus/confx/issues/37))

### Chore

* regenerate and upgrade dependencies

### Doc

* add skills for appx and more documents
* update CHANGELOG and README

### Feat

* app meta context


<a name="v0.4.8"></a>
## [v0.4.8](https://github.com/xoctopus/confx/compare/v0.4.7...v0.4.8)

> 2026-07-23

### Doc

* update CHANGELOG and README


<a name="v0.4.7"></a>
## [v0.4.7](https://github.com/xoctopus/confx/compare/v0.4.7-rc4...v0.4.7)

> 2026-07-23

### Chore

* **deps:** bump lint actions

### Feat

* **confrabbit:** adaptor for rabbitmq


<a name="v0.4.7-rc4"></a>
## [v0.4.7-rc4](https://github.com/xoctopus/confx/compare/v0.4.7-rc3...v0.4.7-rc4)

> 2026-07-13

### Chore

* upgrade dependencies


<a name="v0.4.7-rc3"></a>
## [v0.4.7-rc3](https://github.com/xoctopus/confx/compare/v0.4.7-rc2...v0.4.7-rc3)

> 2026-07-02

### Chore

* prettify text logger output
* bump dependencies


<a name="v0.4.7-rc2"></a>
## [v0.4.7-rc2](https://github.com/xoctopus/confx/compare/v0.4.7-rc1...v0.4.7-rc2)

> 2026-07-02

### Feat

* **confotel:** adaptor for otel


<a name="v0.4.7-rc1"></a>
## [v0.4.7-rc1](https://github.com/xoctopus/confx/compare/v0.4.6...v0.4.7-rc1)

> 2026-06-29

### Feat

* **confrdb:** option.MySQL default interpolate enabled


<a name="v0.4.6"></a>
## [v0.4.6](https://github.com/xoctopus/confx/compare/v0.4.6-rc9...v0.4.6)

> 2026-06-28

### Chore

* upgrade dependencies

### Fix

* **envx:** bug for decoding array/slice


<a name="v0.4.6-rc9"></a>
## [v0.4.6-rc9](https://github.com/xoctopus/confx/compare/v0.4.6-rc8...v0.4.6-rc9)

> 2026-06-27

### Feat

* **conjwt:** BuiltinTokenParser and PermissionValidator


<a name="v0.4.6-rc8"></a>
## [v0.4.6-rc8](https://github.com/xoctopus/confx/compare/v0.4.6-rc7...v0.4.6-rc8)

> 2026-06-26

### Chore

* upgrade dependencies


<a name="v0.4.6-rc7"></a>
## [v0.4.6-rc7](https://github.com/xoctopus/confx/compare/v0.4.6-rc6...v0.4.6-rc7)

> 2026-06-25

### Chore

* upgrade dependencies

### Doc

* update CHANGELOG

### Fix

* **confrdb:** lack of rows


<a name="v0.4.6-rc6"></a>
## [v0.4.6-rc6](https://github.com/xoctopus/confx/compare/v0.4.6-rc5...v0.4.6-rc6)

> 2026-06-25

### Chore

* upgrade deps
* **confjwt:** auth status error and unit tests


<a name="v0.4.6-rc5"></a>
## [v0.4.6-rc5](https://github.com/xoctopus/confx/compare/v0.4.6-rc4...v0.4.6-rc5)

> 2026-06-15

### Feat

* **liveness:** add Detail for liveness result


<a name="v0.4.6-rc4"></a>
## [v0.4.6-rc4](https://github.com/xoctopus/confx/compare/v0.4.6-rc3...v0.4.6-rc4)

> 2026-06-13

### Feat

* session injection


<a name="v0.4.6-rc3"></a>
## [v0.4.6-rc3](https://github.com/xoctopus/confx/compare/v0.4.6-rc2...v0.4.6-rc3)

> 2026-06-13

### Feat

* upgrade sqlx to latest


<a name="v0.4.6-rc2"></a>
## [v0.4.6-rc2](https://github.com/xoctopus/confx/compare/v0.4.6-rc1...v0.4.6-rc2)

> 2026-06-10

### Fix

* auth payload extraction


<a name="v0.4.6-rc1"></a>
## [v0.4.6-rc1](https://github.com/xoctopus/confx/compare/v0.4.5...v0.4.6-rc1)

> 2026-06-10

### Build

* **deps:** bump github.com/xoctopus/x from 0.4.3 to 0.4.4
* **deps:** bump github.com/xoctopus/logx from 0.3.0 to 0.3.1

### Chore

* go fix for mordernization
* **deps:** bump dependencies
* **deps:** bump dependencies

### Ci

* add doris dependencies

### Feat

* **conjwt:** confjwt and authorization


<a name="v0.4.5"></a>
## [v0.4.5](https://github.com/xoctopus/confx/compare/v0.4.4...v0.4.5)

> 2026-03-11

### Fix

* **confpulsar:** ignore pulsar.Endpoing ResourceManager in env parsing


<a name="v0.4.4"></a>
## [v0.4.4](https://github.com/xoctopus/confx/compare/v0.4.3...v0.4.4)

> 2026-03-11

### Fix

* init xxl-job trigger accepting server before spawn


<a name="v0.4.3"></a>
## [v0.4.3](https://github.com/xoctopus/confx/compare/v0.4.2...v0.4.3)

> 2026-03-10

### Fix

* close xxl-job http serve use Close instead of Shutdown


<a name="v0.4.2"></a>
## [v0.4.2](https://github.com/xoctopus/confx/compare/v0.4.1...v0.4.2)

> 2026-03-10

### Chore

* reordered go.mod
* **deps:** bump sqlx to v0.2.3


<a name="v0.4.1"></a>
## [v0.4.1](https://github.com/xoctopus/confx/compare/v0.4.0...v0.4.1)

> 2026-03-10

### Chore

* **deps:** bump xoctopus/{x,logx,schex,sfid} to latest

### Ci

* update golangci.yml
* update Makefile

### Feat

* add initializer, closable interfaces
* **confrdb:** universal config entry for relational database. based on sqlx


<a name="v0.4.0"></a>
## [v0.4.0](https://github.com/xoctopus/confx/compare/v0.3.4...v0.4.0)

> 2026-03-08

### Doc

* update CHANGELOG

### Feat

* **confxxl:** Scheduling API
* **confxxl:** add xxl-job local Scheduling API

### Fix

* **confxxl:** xxl-job response

### Test

* **confxxl:** optimize unit test
* **confxxl:** optimize unit test


<a name="v0.3.4"></a>
## [v0.3.4](https://github.com/xoctopus/confx/compare/v0.3.3...v0.3.4)

> 2026-03-05

### Feat

* **confxxl:** for xxl-job conf entry


<a name="v0.3.3"></a>
## [v0.3.3](https://github.com/xoctopus/confx/compare/v0.3.2...v0.3.3)

> 2026-03-05

### Chore

* rename module

### Ci

* **hack:** add xxl-job database constraints

### Feat

* **types:** types.Endpoint support cluster multi-address


<a name="v0.3.2"></a>
## [v0.3.2](https://github.com/xoctopus/confx/compare/v0.3.1...v0.3.2)

> 2026-02-26

### Chore

* fix devgen doc

### Ci

* **hack:** add pulsar-manager init

### Test

* add unit test


<a name="v0.3.1"></a>
## [v0.3.1](https://github.com/xoctopus/confx/compare/v0.3.0...v0.3.1)

> 2026-02-26

### Chore

* **deps:** bump github.com/xoctopus/logx to v0.2.5

### Doc

* update CHANGELOG

### Feat

* **confpulsar:** message ExpiredAt
* **mq:** add pubsub suite define


<a name="v0.3.0"></a>
## [v0.3.0](https://github.com/xoctopus/confx/compare/v0.2.24...v0.3.0)

> 2026-02-24

### Refactor

* **pkg:** refactor: confpulsar, mq


<a name="v0.2.24"></a>
## [v0.2.24](https://github.com/xoctopus/confx/compare/v0.2.23...v0.2.24)

> 2026-02-15

### Doc

* update CHANGELOG

### Feat

* **confpulsar:** processing mode for subscribing


<a name="v0.2.23"></a>
## [v0.2.23](https://github.com/xoctopus/confx/compare/v0.2.22...v0.2.23)

> 2026-02-10

### Doc

* update CHANGELOG

### Refact

* packages refacted


<a name="v0.2.22"></a>
## [v0.2.22](https://github.com/xoctopus/confx/compare/v0.2.21...v0.2.22)

> 2026-02-02

### Fix

* **appx:** app.root


<a name="v0.2.21"></a>
## [v0.2.21](https://github.com/xoctopus/confx/compare/v0.2.20...v0.2.21)

> 2026-02-02

### Fix

* env override local.yml


<a name="v0.2.20"></a>
## [v0.2.20](https://github.com/xoctopus/confx/compare/v0.2.19...v0.2.20)

> 2026-01-29

### Build

* **deps:** bump github.com/xoctopus/logx from 0.1.1 to 0.1.2 ([#7](https://github.com/xoctopus/confx/issues/7))
* **deps:** bump github.com/xoctopus/x from 0.2.11 to 0.2.12 ([#8](https://github.com/xoctopus/confx/issues/8))
* **deps:** bump github.com/redis/go-redis/v9 from 9.17.2 to 9.17.3 ([#9](https://github.com/xoctopus/confx/issues/9))

### Chore

* code formating

### Feat

* move components/... to pkg/
* **confpulsar:** remove reuse of producer


<a name="v0.2.19"></a>
## [v0.2.19](https://github.com/xoctopus/confx/compare/v0.2.18...v0.2.19)

> 2026-01-23

### Build

* **deps:** bump github.com/xoctopus/genx from 0.1.15 to 0.1.16 ([#6](https://github.com/xoctopus/confx/issues/6))

### Feat

* **confmq:** NewMessageWithID


<a name="v0.2.18"></a>
## [v0.2.18](https://github.com/xoctopus/confx/compare/v0.2.17...v0.2.18)

> 2026-01-16

### Feat

* **types:** add types.Endpoint.SetDefault


<a name="v0.2.17"></a>
## [v0.2.17](https://github.com/xoctopus/confx/compare/v0.2.16...v0.2.17)

> 2026-01-16

### Fix

* **confpulsar:** set message partition key


<a name="v0.2.16"></a>
## [v0.2.16](https://github.com/xoctopus/confx/compare/v0.2.15...v0.2.16)

> 2026-01-16

### Feat

* **confmq:** confmq.Message add pub/sub ordered attributes


<a name="v0.2.15"></a>
## [v0.2.15](https://github.com/xoctopus/confx/compare/v0.2.14...v0.2.15)

> 2026-01-16

### Doc

* update CHANGELOG
* update CHANGELOG

### Fix

* **types:** rename ttl to rtt


<a name="v0.2.14"></a>
## [v0.2.14](https://github.com/xoctopus/confx/compare/v0.2.13...v0.2.14)

> 2026-01-15

### Doc

* update CHANGELOG

### Feat

* **confpulsar:** add tenant and namespace option


<a name="v0.2.13"></a>
## [v0.2.13](https://github.com/xoctopus/confx/compare/v0.2.12...v0.2.13)

> 2026-01-14

### Feat

* **types:** endpoint add IsZero and AddOption


<a name="v0.2.12"></a>
## [v0.2.12](https://github.com/xoctopus/confx/compare/v0.2.11...v0.2.12)

> 2026-01-14

### Fix

* **confpulsar:** WithPubAccessMode


<a name="v0.2.11"></a>
## [v0.2.11](https://github.com/xoctopus/confx/compare/v0.2.10...v0.2.11)

> 2026-01-12

### Doc

* update CHANGELOG

### Feat

* **confpulsar:** nack backoff policy


<a name="v0.2.10"></a>
## [v0.2.10](https://github.com/xoctopus/confx/compare/v0.2.9...v0.2.10)

> 2026-01-12

### Feat

* **confpulsar:** enrich pulsar pub/sub options


<a name="v0.2.9"></a>
## [v0.2.9](https://github.com/xoctopus/confx/compare/v0.2.7...v0.2.9)

> 2026-01-09

### Chore

* **confpulsar:** add Publish/Subscribe/producer logs

### Feat

* **confpulsar:** enrich pulsar pub/sub options
* **confpulsar:** retry message when consumer handler failed


<a name="v0.2.7"></a>
## [v0.2.7](https://github.com/xoctopus/confx/compare/v0.2.6...v0.2.7)

> 2026-01-07

### Doc

* update components documents
* update changelog


<a name="v0.2.6"></a>
## [v0.2.6](https://github.com/xoctopus/confx/compare/v0.2.5...v0.2.6)

> 2026-01-07

### Ci

* update Makefile

### Doc

* update changelog

### Feat

* async call with once callback
* **confpulsar:** producer options
* **types:** universal Endpoint with custom Option and LivenessChecker

### Fix

* close client if init failed

### Test

* **confpulsar:** fix pulsar liveness check and optimize testing


<a name="v0.2.5"></a>
## [v0.2.5](https://github.com/xoctopus/confx/compare/v0.2.4...v0.2.5)

> 2026-01-05

### Build

* **deps:** bump codecov/codecov-action from 4 to 5 ([#1](https://github.com/xoctopus/confx/issues/1))
* **deps:** bump actions/setup-go from 5 to 6 ([#2](https://github.com/xoctopus/confx/issues/2))
* **deps:** bump actions/checkout from 4 to 6 ([#3](https://github.com/xoctopus/confx/issues/3))
* **deps:** bump github.com/xoctopus/x from 0.2.10 to 0.2.11 ([#4](https://github.com/xoctopus/confx/issues/4))
* **deps:** bump github.com/xoctopus/genx from 0.1.14 to 0.1.15 ([#5](https://github.com/xoctopus/confx/issues/5))

### Feat

* **confpulsar:** endpoint options
* **types:** duration for url values


<a name="v0.2.4"></a>
## [v0.2.4](https://github.com/xoctopus/confx/compare/v0.2.3...v0.2.4)

> 2026-01-04

### Chore

* update dependencies
* update dependencies


<a name="v0.2.3"></a>
## [v0.2.3](https://github.com/xoctopus/confx/compare/v0.2.2...v0.2.3)

> 2026-01-04

### Chore

* rename injector

### Ci

* fix hack and Makefile

### Feat

* **appx:** appx.Conf with context
* **cmdx:** flag no option default value

### Fix

* endpoint retrier
* **cmdx:** NoOptionDefVal

### Test

* fix unit test


<a name="v0.2.2"></a>
## [v0.2.2](https://github.com/xoctopus/confx/compare/v0.2.1...v0.2.2)

> 2026-01-01

### Ci

* update ci.yml


<a name="v0.2.1"></a>
## [v0.2.1](https://github.com/xoctopus/confx/compare/v0.2.0...v0.2.1)

> 2026-01-01

### Feat

* **cmdx:** easy cli flag parser


<a name="v0.2.0"></a>
## [v0.2.0](https://github.com/xoctopus/confx/compare/v0.1.7...v0.2.0)

> 2025-12-25

### Chore

* **envconf:** code formatted

### Feat

* **envconf:** stronger validation

### Refact

* envconf and confapp

### Test

* **confmws:** fix unit test
* **envconf:** remove testdata import


<a name="v0.1.7"></a>
## [v0.1.7](https://github.com/xoctopus/confx/compare/v0.1.6...v0.1.7)

> 2025-02-10

### Chore

* add test depends files
* cleanup temporory files
* **confcmd:** update example


<a name="v0.1.6"></a>
## [v0.1.6](https://github.com/xoctopus/confx/compare/v0.1.5...v0.1.6)

> 2024-07-31


<a name="v0.1.5"></a>
## [v0.1.5](https://github.com/xoctopus/confx/compare/v0.1.4...v0.1.5)

> 2024-07-19


<a name="v0.1.4"></a>
## [v0.1.4](https://github.com/xoctopus/confx/compare/v0.1.3...v0.1.4)

> 2024-07-19


<a name="v0.1.3"></a>
## [v0.1.3](https://github.com/xoctopus/confx/compare/v0.1.2...v0.1.3)

> 2024-07-19


<a name="v0.1.2"></a>
## [v0.1.2](https://github.com/xoctopus/confx/compare/v0.1.1...v0.1.2)

> 2024-07-19

### Fix

* **confapp:** fix app meta overwrite `DefaultMeta`

### Refactor

* **confcmd:** refactor confcmd


<a name="v0.1.1"></a>
## [v0.1.1](https://github.com/xoctopus/confx/compare/v0.1.0...v0.1.1)

> 2024-07-09

### Feat

* **confapp:** gen default when app configured, fix masked string


<a name="v0.1.0"></a>
## [v0.1.0](https://github.com/xoctopus/confx/compare/v0.0.8...v0.1.0)

> 2024-07-09

### Fix

* **envconf:** fix slice and map en(de)coder and add constraints of map key


<a name="v0.0.8"></a>
## [v0.0.8](https://github.com/xoctopus/confx/compare/v0.0.7...v0.0.8)

> 2024-06-13

### Docs

* update README

### Test

* update flagValue unit test


<a name="v0.0.7"></a>
## [v0.0.7](https://github.com/xoctopus/confx/compare/v0.0.6...v0.0.7)

> 2024-06-02

### Docs

* update README

### Feat

* **confcmd:** add flag options: persistent, shorthand and no option default value
* **confcmd:** update Executor interface

### Test

* add unit test

### BREAKING CHANGE


`Executor` interface changed


<a name="v0.0.6"></a>
## [v0.0.6](https://github.com/xoctopus/confx/compare/v0.0.5...v0.0.6)

> 2024-06-01

### Feat

* **confcmd:** flags can be parsed by `encoding.TextUnmarshaller/TextMarshaller` if it was impled


<a name="v0.0.5"></a>
## [v0.0.5](https://github.com/xoctopus/confx/compare/v0.0.4...v0.0.5)

> 2024-05-29

### Feat

* **confcmd:** use env var to cover default value


<a name="v0.0.4"></a>
## [v0.0.4](https://github.com/xoctopus/confx/compare/v0.0.3...v0.0.4)

> 2024-05-29

### Build

* makefile add code format entry

### Refactor

* **confcmd:** rewrite executor interface and add unit test


<a name="v0.0.3"></a>
## v0.0.3

> 2024-05-28

### Build

* xgo experiment

### Chore

* clean build file add gitignore
* **confapp:** output more panic information

### Ci

* modify github workflow for triggering ci on tags
* add github ci workflow

### Docs

* add README
* add license

### Feat

* upgrade x v0.0.9=>v0.0.10
* update go mod
* upgrade go modules
* **commands:** defines commands for generate ci, config and workflow files
* **confapp:** complete confapp dev and add an example
* **confapp:** add example for confapp
* **confapp:** impls universal go command app (wip)
* **confcmd:** command facotry from struct value
* **envconf:** add `Var` option for more var description
* **envconf:** add var group marshaling methods
* **envconf:** add envconf for encoding or decoding dotenv

### Refactor

* rename module, migrated to xoctopus

### Test

* fix confapp unit test
* **confapp:** fix unit test

