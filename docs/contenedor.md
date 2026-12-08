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

La imagen se construye una vez y se usa cada vez que se pasan los tests, así que lo que importa es lo que tarda en pasarlos.

Para cada imagen que pase el criterio de aceptación construyo la imagen con todo lo necesario y mido con hyperfine lo que tarda en pasar los tests con:

    docker run -u 1001 -t -v `pwd`:/app/test <imagen>

Elijo la que tarde menos de media. Si la diferencia entre varias es menor que su desviación, las considero iguales.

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

