# Herramientas de test

## Biblioteca de aserciones

### Criterios

1. **Tiempo de `go test`**: cuánto tarda de media `go test -count=1` con el mismo test escrito con cada una, medido con hyperfine. Incluye compilar y enlazar el binario del test con la biblioteca, además de ejecutarlo, porque es lo que se lanza cada vez con `make test`.

### Opciones

He buscado las opciones en la sección "Testing Frameworks" del repo awesome-go (https://github.com/avelino/awesome-go#testing-frameworks). Como ahí están mezclados los tres niveles con herramientas para otros tipos de test, me he quedado solo con las que sirven para comprobar el resultado de un test unitario. Además, considero no usar ninguna biblioteca, ya que el paquete `testing` permite comprobar los resultados sin ella. Las opciones son:

- Ninguna biblioteca: comprobar con un `if` y marcar el fallo con `t.Errorf` del paquete `testing`, que es lo que recomienda la wiki de Go (https://go.dev/wiki/TestComments).
- go-cmp (https://github.com/google/go-cmp): Solo compara dos valores y devuelve la diferencia; el fallo se marca igualmente con `t.Errorf`.
- Bibliotecas con funciones de aserción: assert (https://github.com/go-playground/assert), be (https://github.com/earthboundkid/be), go-testdeep (https://github.com/maxatome/go-testdeep), is (https://github.com/matryer/is), should (https://github.com/Kairum-Labs/should), trial (https://github.com/jgroeneveld/trial), Tt (https://github.com/vcaesar/tt), testza (https://github.com/MarvinJWendt/testza), got (https://github.com/ysmood/got) y los paquetes `assert` de Testify (https://github.com/stretchr/testify) y de gotest.tools (https://github.com/gotestyourself/gotest.tools). testza y got se presentan como frameworks, pero lo que añaden a `testing` son aserciones.
- Bibliotecas de matchers o de estilo BDD, que se leen más como una frase: gomega (https://github.com/onsi/gomega), gocrest (https://github.com/corbym/gocrest), Hamcrest (https://github.com/rdrdr/hamcrest) y go-testpredicate (https://github.com/maargenton/go-testpredicate).

### Pruebas

Escribo con cada opción el mismo test del proyecto, que comprueba que `ResultadoParticipo` devuelve `ErrorPuntosNegativos` cuando los puntos son negativos (el de `resultado_test.go` en fcf1223, antes de que la comprobación pasara a `pagina.go`). Cada opción va en un módulo aparte del repositorio con una copia del paquete `ranking`. Hamcrest no lo pruebo porque es de antes de Go 1 y no compila con las versiones de ahora.

Para el criterio mido `go test -count=1` de cada opción con `hyperfine --warmup 3`. Pongo `-count=1` para que Go no tire de la caché y ejecute el test cada vez. Uso la media ± σ.

![Medida de las bibliotecas de aserciones](../imgs/aserciones1.png)
![Resumen de las bibliotecas de aserciones](../imgs/aserciones2.png)

Las más lentas son Testify, tt, got y gomega, que tardan entre 404 ms y 445 ms. No usar ninguna biblioteca, should, trial, assert de go-playground, go-testpredicate, is, be y gocrest tardan entre 253 ms y 263 ms, pero cada una tiene una σ de entre 14 ms y 36 ms, así que no se puede decir cuál es la más rápida. go-testdeep tarda 276 ms, pero con una σ de 46 ms, así que también podría estar con ellas. Vuelvo a medir esas 9 con `--runs 30`: las 8 primeras quedan todas entre 239,5 ms y 248,7 ms y go-testdeep tarda 287,0 ms, 1,20 ± 0,12 veces más, así que queda por detrás.

![Medida de las 8 más rápidas con 30 ejecuciones](../imgs/aserciones-empate.png)

### Decisión final

No usar ninguna biblioteca tarda lo mismo que las más rápidas, así que añadir una no aporta nada. Por eso no uso biblioteca de aserciones.

## Test runner o framework

### Criterios

1. **Código aparte de los tests**: cuántos ficheros y líneas hay que escribir, además de los propios tests, para que `go test` los ejecute.
2. **Tiempo de `go test`**: cuánto tarda de media `go test -count=1` con todos los tests del proyecto escritos con cada uno, medido con hyperfine. Si las medidas se solapan con la σ, cuentan como empate.

Elegiré el más rápido sesún el criterio 2, el tiempo de go test. En caso de empate, el desempate lo hará el criterio 1, siendo el que menos código a parte de los test tenga el elegido.

### Opciones

He buscado en la misma sección de awesome-go las que sirven para agrupar los tests en subtests, para escribirlos en estilo BDD o para crear fixtures y funciones que se ejecutan antes o después de cada test o de todos los tests. Además, considero el paquete `testing` de Go, que ya permite agrupar los tests en subtests. Las opciones son:

- El paquete `testing` (https://pkg.go.dev/testing), que viene con Go.
- De estilo BDD, en los que los tests se escriben de una forma más parecida al lenguaje natural: ginkgo (https://github.com/onsi/ginkgo), GoConvey (https://github.com/smartystreets/goconvey), goblin (https://github.com/franela/goblin), gogiven (https://github.com/corbym/gogiven), gospecify (https://github.com/stesla/gospecify), testcase (https://github.com/adamluzsi/testcase) y biff (https://github.com/fulldump/biff).
- De estilo BDD con los tests escritos en ficheros de texto aparte (`.feature`): godog (https://github.com/cucumber/godog) y gherkingen (https://github.com/hedhyw/gherkingen).
- Con fixtures y funciones que se ejecutan antes o después de los tests: gocheck (https://github.com/go-check/check), gosuite (https://github.com/pavlo/gosuite), Testo (https://github.com/ozontech/testo), axiom (https://github.com/Nikita-Filonov/axiom), fixenv (https://github.com/rekby/fixenv) y el paquete `suite` de Testify (https://github.com/stretchr/testify).

### Pruebas

Paso los tests del paquete `ranking` (los de `historico_test.go`) a cada framework, en una copia del paquete fuera del repositorio. Las versiones de cada framework las genero con IA, y compruebo que fallan si cambio a propósito la regla del 0, la de los resultados distintos o la de los paréntesis del nombre. gospecify no lo pruebo porque no compila: tiene dos paquetes distintos en el mismo directorio. Todos los demás pueden escribir los tests del proyecto.

Para el primer criterio, `testing`, biff, fixenv, GoConvey, gogiven y testcase no necesitan nada aparte de los tests. goblin necesita unas 5 líneas para adaptar su objeto `G`, que no tiene `Helper()`, y axiom otras 5 para crear el runner. ginkgo necesita un fichero que lance la suite (11 líneas); gocheck y Testo, registrar la suite y lanzarla desde un test (13); la suite de Testify, 15, y gosuite, 18, porque obliga a escribir cuatro métodos aunque estén vacíos. gherkingen necesita el fichero `.feature` con los escenarios (42 líneas), y godog, además del `.feature`, las funciones de cada paso y el test que los lanza (183 líneas).

Para el segundo criterio mido `go test -count=1` de cada uno con `hyperfine --warmup 3 --runs 30`.

![Medida de los test runners o frameworks](../imgs/frameworks1.png)
![Resumen de los test runners o frameworks](../imgs/frameworks2.png)

gherkingen es el más rápido, con 267,4 ms ± 20,7 ms. biff, goblin, `testing`, axiom, fixenv, GoConvey, gosuite, gocheck y Testo tardan entre 268,9 ms y 311,0 ms, y con la σ se solapan con él, así que empatan. gogiven (316,4 ms ± 20,0 ms), godog, la suite de Testify, ginkgo y testcase (742,4 ms ± 19,5 ms) tardan más.

### Decisión final

De los diez que empatan en tiempo, `testing`, biff, fixenv y GoConvey no necesitan código aparte de los tests, así que según mis criterios los cuatro son igual de válidos. Usaré `testing`.

## Herramienta CLI para ejecutar los tests

### Criterios

1. **No escribir en el repositorio**: al lanzar los tests no puede crear ni modificar ficheros dentro del repositorio, o tiene que dejar configurar dónde lo hace. La que no lo cumpla queda fuera.
2. **Tiempo de lanzar los tests**: cuánto tarda de media cada herramienta en lanzar el mismo test, medido con hyperfine. Incluye compilar y enlazar el binario del test, además de ejecutarlo, porque es lo que se lanza cada vez con `make test`.

### Opciones

Go ya trae una orden que ejecuta los tests, `go test`. En la misma sección de awesome-go aparece además ginkgo, que trae su propia orden para ejecutar los tests. GoConvey también trae una, `goconvey`, pero lo que hace es arrancar un servidor que enseña los resultados en el navegador, no lanzar los tests, así que no es lo que busco. Las opciones son:

- `go test` (https://pkg.go.dev/cmd/go#hdr-Test_packages), que viene con Go.
- `ginkgo`, la orden de ginkgo (https://github.com/onsi/ginkgo), que ejecuta los tests desde la terminal.

### Pruebas

`go test` pasa los tests sin permisos de escritura. `ginkgo` falla: compila el binario de los tests (`cli.test`) dentro del directorio del paquete. No tiene ninguna opción para cambiar dónde lo hace, así que lo descarto.

### Decisión final

`ginkgo` queda fuera por el primer criterio, así que usaré `go test`.
