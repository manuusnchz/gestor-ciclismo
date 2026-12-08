# Elección de la imagen base

La imagen es solo para pasar los tests del proyecto con `make test`.

## Criterios de búsqueda

Busco en Docker Hub imágenes de tres tipos:

- Imágenes de Go: `golang` y sus variantes.
- Imágenes de sistema operativo sin Go, sobre las que instalo yo la última versión estable de Go y make.
- Imágenes que traen Go y que mantienen otros, buscando "golang" en Docker Hub.

## Criterio de aceptación

Con la imagen se pueden pasar los tests con la última versión estable de Go, sin fijar ninguna versión concreta.

Tener Go y make dentro de la imagen no es un criterio, porque se pueden instalar al construirla en cualquiera de las imágenes, así que no sirve para descartar ninguna.

## Criterio de elección

La imagen se construye una vez y se usa cada vez que se pasan los tests, así que lo que importa es lo que tarda en pasarlos.

Para cada imagen que pase el criterio de aceptación construyo la imagen con todo lo necesario y mido con hyperfine lo que tarda en pasar los tests con:

    docker run -u 1001 -t -v `pwd`:/app/test <imagen>

Elijo la que tarde menos de media. Si la diferencia entre varias es menor que su desviación, las considero iguales.
