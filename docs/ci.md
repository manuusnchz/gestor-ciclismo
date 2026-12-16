# Elección de los sistemas de integración continua

Cada sistema de integración continua tiene que lanzar `make test` cada vez que se hace push y mostrar el resultado en GitHub. Monto tres, o cuatro si hay empate.

## Requisitos

Antes de mirar ningún sistema, fijo lo que tiene que cumplir. Un sistema que no cumpla alguno queda fuera y no lo mido.

1. **El resultado se ve en GitHub, como *check run* o como *status* del commit.** El guion pide usar la Checks API para que los tests de la asignatura detecten el resultado, y en el checklist lo pide «en los sistemas en los que sea necesario». Por eso me basta con que al menos uno de los que monto publique *check runs*. Para saber qué publica cada sistema miro su documentación o, si no lo deja claro, el último commit de un repositorio público que lo use (`gh api repos/<repo>/commits/<sha>/check-runs` y `/status`).
2. **Es gratuito para repositorios públicos sin tener que poner máquinas propias, solicitarlo ni dar datos de pago.** Lo compruebo en la página de precios de cada sistema y la enlazo.

## Criterio de elección

Entre los que cumplen los requisitos, elijo los tres que menos tardan en dar el resultado de los tests. Si entre esos tres no hay ninguno que publique *check runs*, cambio el tercero por el más rápido de los que sí los publican.

El tiempo que cuento es el que va desde que empieza la ejecución hasta que termina, y lo saco de GitHub, que es la misma fuente para todos los sistemas. En los que publican *check runs* es la diferencia entre su `started_at` y su `completed_at`. En los que solo publican *status* es la diferencia entre el primer *status* que publican en el commit, el de «pending», y el último, el del resultado (`gh api repos/manuusnchz/gestor-ciclismo/commits/<sha>/statuses`). Algunos sistemas publican el «pending» antes de que arranque la máquina, así que en ellos este tiempo puede incluir parte de la espera; lo indico junto a los resultados. Para medir, todos ejecutan lo mismo: el contenedor del objetivo 5, `manuusanchz/gestor-ciclismo` de Docker Hub, con `docker run -u 1001 -v "$PWD":/app/test:ro`, que lanza `make test`. Así cada sistema descarga la misma imagen y hace el mismo trabajo, y lo único que cambia es el sistema. Todos tienen Docker en sus máquinas (en CircleCI, con el ejecutor `machine`).

Lanzo cada sistema 20 veces, en rondas separadas por 4 minutos, unas dos horas en total, y uso la media ± σ, como en las medidas de los objetivos anteriores. Los ficheros de configuración para medir van en un commit de esta rama, y en vez de hacer un commit por ejecución relanzo ese mismo commit desde cada sistema (en GitHub Actions con `gh run rerun`, en los demás con su API para volver a lanzarlo), para que no queden 20 commits vacíos en la historia. En cada ronda los relanzo todos seguidos, así que se miden casi en el mismo momento y siempre con el mismo commit.

Si los intervalos media ± σ de dos sistemas se solapan, los considero empatados. El empate solo cambia algo si queda en el tercer puesto, que es donde se decide cuál entra. En ese caso desempato por el tiempo total hasta tener el resultado: desde que relanzo el sistema, apuntando la hora justo antes, hasta su `completed_at` o su último *status*. Incluye la espera hasta que arranca, que también es tiempo que tardo en ver el resultado, y sale de las mismas 20 ejecuciones. Si siguen empatados, monto los dos.

Esta forma de lanzar los tests es solo para comparar. La configuración final de los tres elegidos es distinta, porque si los tres lanzan la misma imagen prueban tres veces la misma versión de Go, y el guion pide no comprobar lo mismo varias veces. Uno usa el contenedor directamente como entorno del trabajo, adaptando la imagen si hace falta; otro prueba la versión de desarrollo de Go; y el tercero prueba algo que no hagan los otros dos. Cuando termine de medir, cambio en otro commit los ficheros de medida por esta configuración final, y explico por qué quito los de los sistemas que no elijo.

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

## Versiones de Go

Pruebo dos de los tres tipos de versiones de los que habla el guion: la estable, que hay que probar siempre porque es con la que se despliega, y la de desarrollo, para enterarme antes de que salga la siguiente versión de si cambia algo que uso. No pruebo una LTS porque Go no tiene: según su política de versiones (https://go.dev/doc/devel/release#policy), cada versión principal tiene soporte hasta que salen las dos siguientes, así que la única con soporte aparte de la estable es la anterior, la 1.26. Esa no la pruebo porque `go.mod` pide como mínimo la 1.27.3, así que el proyecto no está pensado para funcionar con ella: Go, al ver esa línea, descargaría la 1.27.3 y probaría con esa en lugar de con la 1.26.

La estable la pruebo en CircleCI con el contenedor del objetivo 5, que instala la última versión que indica https://go.dev/VERSION?m=text cada vez que se construye la imagen, y la imagen se vuelve a construir cada semana. Así siempre es la estable del momento sin escribir ningún número de versión. La de desarrollo la pruebo en GitHub Actions con la imagen oficial `golang:tip` (https://hub.docker.com/_/golang), que se construye a partir de la rama principal de Go; hoy trae `go1.28-devel`. Esa imagen ya tiene `make` y `git`, así que el trabajo lanza `make test` igual que en el contenedor. Cada versión se prueba en un solo sistema, para no comprobar lo mismo dos veces.

El contenedor lo uso en CircleCI porque su ejecutor `docker` lanza los pasos del trabajo dentro de la imagen que se le indica (https://circleci.com/docs/guides/execute/using-docker/), que es lo que pide el guion. En Buildkite no se puede con esta imagen: sus máquinas ejecutan los trabajos como root y no admiten imágenes con otro usuario en `USER` (https://buildkite.com/docs/agent/buildkite-hosted/linux/custom-base-images), y la del objetivo 5 tiene que ejecutar los tests con un usuario sin privilegios.
