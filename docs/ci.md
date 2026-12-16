# Elección de los sistemas de integración continua

Cada sistema de integración continua tiene que lanzar `make test` cada vez que se hace push y mostrar el resultado en GitHub. Monto tres, o cuatro si hay empate.

## Requisitos

Antes de mirar ningún sistema, fijo lo que tiene que cumplir. Un sistema que no cumpla alguno queda fuera y no lo mido.

1. **El resultado se ve en GitHub, como *check run* o como *status* del commit.** El guion pide usar la Checks API para que los tests de la asignatura detecten el resultado, y en el checklist lo pide «en los sistemas en los que sea necesario». Por eso me basta con que al menos uno de los que monto publique *check runs*. Para saber qué publica cada sistema miro su documentación o, si no lo deja claro, el último commit de un repositorio público que lo use (`gh api repos/<repo>/commits/<sha>/check-runs` y `/status`).
2. **Es gratuito para repositorios públicos sin tener que poner máquinas propias, solicitarlo ni dar datos de pago.** Lo compruebo en la página de precios de cada sistema y la enlazo.

## Criterio de elección

Entre los que cumplen los requisitos, elijo los tres que menos tardan en dar el resultado de los tests. Si entre esos tres no hay ninguno que publique *check runs*, cambio el tercero por el más rápido de los que sí los publican.

El tiempo que cuento es el que va desde que empieza la ejecución hasta que termina, tomado de la Checks API de GitHub, que es la misma fuente para todos los sistemas. Para medir, todos ejecutan lo mismo: el contenedor del objetivo 5, `manuusanchz/gestor-ciclismo` de Docker Hub, con `docker run -u 1001 -v "$PWD":/app/test:ro`, que lanza `make test`. Así cada sistema descarga la misma imagen y hace el mismo trabajo, y lo único que cambia es el sistema. Todos tienen Docker en sus máquinas (en CircleCI, con el ejecutor `machine`).

Lanzo cada sistema 30 veces, repartidas en horas distintas, y uso la media ± σ, como en las medidas de los objetivos anteriores. Cada vez hago push de un commit vacío en una rama aparte, `medidas-ci`, que borro al terminar, para que los 30 commits no queden en la historia. Un mismo push lanza a la vez todos los sistemas, así que todos se miden en el mismo momento y con el mismo commit.

Si los intervalos media ± σ de dos sistemas se solapan, los considero empatados. El empate solo cambia algo si queda en el tercer puesto, que es donde se decide cuál entra. En ese caso desempato por el tiempo en cola: desde que hago push, apuntando la hora justo antes, hasta el `started_at` de su *check run*. Es tiempo que también espero hasta tener el resultado, y sale de las mismas 30 ejecuciones. Si siguen empatados, monto los dos.

Esta forma de lanzar los tests es solo para comparar. La configuración final de los tres elegidos es distinta, porque si los tres lanzan la misma imagen prueban tres veces la misma versión de Go, y el guion pide no comprobar lo mismo varias veces. Uno usa el contenedor directamente como entorno del trabajo, adaptando la imagen si hace falta; otro prueba varias versiones de Go; y el tercero prueba algo que no hagan los otros dos.

## Sistemas que examino

Parto de los tres que nombra el guion, GitHub Actions, CircleCI y Semaphore, y añado otros que se conectan a GitHub con una GitHub App. Su app dice qué permisos pide; si no pide `checks: write`, no puede usar la Checks API. Que lo pida no basta: compruebo en su documentación o con una ejecución real que de verdad la usa.

### Cumplen los requisitos

Son los que mido.

- **GitHub Actions.** Integrado en GitHub. Según su documentación (https://docs.github.com/en/pull-requests/reference/status-checks), genera *checks* y no *status* cuando se ejecuta un workflow. Configuración en `.github/workflows/`. Según su documentación de facturación (https://docs.github.com/en/billing/concepts/product-billing/github-actions), los runners estándar son gratuitos en repositorios públicos.
- **CircleCI.** Su app CircleCI Checks (https://github.com/apps/circleci-checks) pide `checks: write`, pero hay que activarla aparte. Configuración en `.circleci/config.yml`. Según su documentación de créditos (https://circleci.com/docs/guides/plans-pricing/credits/), el plan gratuito da hasta 400.000 créditos al mes para builds Linux de repositorios públicos, sin tener que activar nada.
- **Semaphore.** Su documentación (https://docs.semaphore.io/using-semaphore/projects) solo dice que envía «status checks», pero en los repositorios que lo usan publica *status*, por ejemplo `ci/semaphoreci/push` en https://github.com/confluentinc/confluent-kafka-go/commit/d98c143236c40ec94c8fb81407fe0d383861a0eb. Configuración en `.semaphore/semaphore.yml`. Según su página de precios (https://semaphore.io/pricing), el plan gratuito da 15 $ de créditos al mes.
- **AppVeyor.** Publica *status*, por ejemplo `continuous-integration/appveyor/branch` en https://github.com/coin-or/Ipopt/commit/cc3307136498793f38d51f7a02f70652d724083a. Configuración en `appveyor.yml`. Según su página de precios (https://www.appveyor.com/pricing), es gratuito para proyectos públicos, pero no dice si incluye las máquinas Linux; lo compruebo con la misma ejecución.
- **Buildkite.** Publica *status* (https://buildkite.com/docs/integrations/github), por ejemplo `buildkite/ci` en https://github.com/checkstyle/checkstyle/commit/f53306e76660764f559460d73807b5988fa3b1f8. La configuración va en `.buildkite/pipeline.yml`, aunque hay que crear el pipeline en su web con un paso que lo cargue. Según su página de precios (https://buildkite.com/pricing/), el plan gratuito incluye hasta 2.000 minutos al mes en sus máquinas Linux, que traen Docker.

### Descartados

- **Travis CI.** Su app (https://github.com/apps/travis-ci) pide `checks: write`. Configuración en `.travis.yml`. No cumple el requisito 2: según su FAQ de facturación (https://docs.travis-ci.com/user/billing-faq/), solo tiene un plan de prueba con créditos, que exige validar una tarjeta, y los créditos para código abierto hay que pedirlos a su soporte.
- **Azure Pipelines.** Su app (https://github.com/apps/azure-pipelines) pide `checks: write`. Configuración en `azure-pipelines.yml`. No cumple el requisito 2: según su documentación (https://learn.microsoft.com/azure/devops/pipelines/licensing/concurrent-jobs), ya no se pueden crear proyectos públicos, y el trabajo gratuito de los privados exige vincular una suscripción de Azure.
- **Jenkins.** Hay que instalarlo en una máquina propia, así que no cumple el requisito 2.
