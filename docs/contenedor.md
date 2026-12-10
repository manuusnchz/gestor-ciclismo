# Elección de la imagen base

La imagen es solo para pasar los tests del proyecto con `make test`.

## Criterios de búsqueda

Busco en Docker Hub imágenes de tres tipos:

- Imágenes de Go: `golang` y sus variantes.
- Imágenes de sistema operativo sin Go, sobre las que instalo yo la última versión estable de Go y make. Solo uso Debian y Alpine, que son los sistemas sobre los que está construida `golang`, para comparar en cada uno instalar Go yo con usar la imagen de Go.
- Imágenes que traen Go y que mantienen otros, buscando "golang" en Docker Hub, mirando la primera página de resultados ordenada por «Best match».

## Criterio de aceptación

Con la imagen se pueden pasar los tests con la última versión estable de Go, sin fijar ninguna versión concreta.

Tener Go y make dentro de la imagen no es un criterio, porque se pueden instalar al construirla en cualquiera de las imágenes, así que no sirve para descartar ninguna.

## Criterio de elección

La imagen se usa en máquinas que no la tienen, como la del profesor o GitHub Actions, así que para pasar los tests primero hay que descargarla y después ejecutarla.

La ejecución no depende de la imagen: todas las que pasan el criterio de aceptación tienen la misma versión de Go, y como la caché de Go está vacía cada vez que arranca un contenedor, casi todo lo que tarda `make test` es compilar lo mismo con el mismo compilador. Lo compruebo en [Mediciones](#mediciones), lanzando cada imagen con:

    docker run -u 1001 -t -v `pwd`:/app/test <imagen>

Por eso elijo la imagen en la que menos hay que descargar, que saco de la columna `CONTENT SIZE` de `docker images`: es el tamaño comprimido de la imagen, lo que se baja, y no lo que ocupa en disco.

## Candidatas

### Imágenes de Go

La imagen `golang` tiene variantes sobre Debian y sobre Alpine. De cada variante hay etiquetas con el número de versión de Go y una sin número, que es la que sigue a la última versión estable.

Me quedo con:

- `golang:latest`, sobre Debian trixie, la última versión de Debian.
- `golang:alpine`, sobre Alpine 3.25, la última versión de Alpine.

### Imágenes de sistema operativo

Sobre cada una instalo la última versión estable de Go y make, y uso la etiqueta que sigue a la última versión del sistema:

- `debian:latest`, que es Debian trixie, el mismo sistema que `golang:latest`.
- `alpine:latest`, que es Alpine 3.25, el mismo sistema que `golang:alpine`.

### Imágenes de terceros

Me quedo con las que tienen etiqueta `latest` actualizada después de que saliera la última versión estable de Go:

- `bitnami/golang:latest`
- `alpinelinux/golang:latest`
- `webhippie/golang:latest`

## Pruebas

Para cada candidata he adaptado el mismo `Dockerfile` hasta que pasan los tests con la orden con la que lo lanza el profesor:

- `golang:latest` ([7928d62](https://github.com/manuusnchz/gestor-ciclismo/commit/7928d62))
- `golang:alpine` ([8baf174](https://github.com/manuusnchz/gestor-ciclismo/commit/8baf174))
- `debian:latest` ([de1960a](https://github.com/manuusnchz/gestor-ciclismo/commit/de1960a))
- `alpine:latest` ([5da130b](https://github.com/manuusnchz/gestor-ciclismo/commit/5da130b))
- `bitnami/golang:latest` ([57d741b](https://github.com/manuusnchz/gestor-ciclismo/commit/57d741b))
- `webhippie/golang:latest` ([50a1992](https://github.com/manuusnchz/gestor-ciclismo/commit/50a1992))

`alpinelinux/golang:latest` no pasa el criterio de aceptación: trae Go 1.27.4 y no la última versión estable, que es la 1.27.5.

## Mediciones

Mido cada imagen con hyperfine, con 3 ejecuciones de calentamiento y 30 medidas, lanzándola con `docker run --rm -u 1001 -v "$PWD":/app/test:ro`. Quito `-t` porque hyperfine no le da un terminal y añado `--rm` para que no se acumulen los contenedores; los dos cambios son iguales para todas las imágenes. Las imágenes ya están descargadas, así que esto mide solo la ejecución; lo que hay que descargar lo mido aparte en [Elección](#elección).

![Tiempo de pasar los tests con cada imagen](../imgs/contenedor1.png)

- `webhippie/golang:latest`: 5,764 s ± 0,176 s
- `bitnami/golang:latest`: 5,766 s ± 0,147 s
- `alpine:latest`: 5,769 s ± 0,147 s
- `golang:alpine`: 5,780 s ± 0,171 s
- `debian:latest`: 5,785 s ± 0,173 s
- `golang:latest`: 5,914 s ± 0,328 s

Todas tardan lo mismo, así que la ejecución no sirve para elegir entre ellas: la mayor diferencia, 0,15 s entre `webhippie/golang` y `golang:latest`, es menor que la desviación de `golang:latest`, 0,328 s.

La parte que pone la imagen es muy pequeña. Arrancar el contenedor sin pasar los tests (`docker run --rm -u 1001 <imagen> true`) tarda entre 0,33 s y 0,35 s según la imagen. Dentro del contenedor, `go test -count=1 ./...` tarda 5,30 s con la caché vacía y 0,28 s si se lanza otra vez con la caché ya llena, así que casi todo el tiempo es compilar:

![Tiempo de arrancar cada imagen y de los tests con la caché vacía y llena](../imgs/contenedor3.png)

## Elección

Como la ejecución no distingue entre ellas, elijo por la descarga. La saco de la columna `CONTENT SIZE` de `docker images`:

![Tamaño de cada imagen](../imgs/contenedor2.png)

- `alpine:latest`: 75,3 MB
- `golang:alpine`: 75,6 MB
- `debian:latest`: 151 MB
- `bitnami/golang:latest`: 252 MB
- `webhippie/golang:latest`: 260 MB
- `golang:latest`: 323 MB

Elijo `alpine:latest`, que es la que menos ocupa.
