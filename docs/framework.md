# Framework para el API

El API tiene que permitir consultar las puntuaciones de una carrera sin tocar el código (#51).

## Requisitos

1. **Está pensado para hacer un API**, según su descripción en la sección «Web Frameworks» de awesome-go (https://github.com/avelino/awesome-go#web-frameworks). La aplicación solo va a responder consultas, no tiene páginas web.
2. **Ha publicado alguna versión en el último año**, según pkg.go.dev (https://pkg.go.dev). Si nadie lo mantiene, los fallos que aparezcan se quedan sin arreglar.

## Criterio

El tiempo que tarda en responder a una petición, cuanto menos mejor. Se mide con `go test -bench`, repitiendo 20 veces, y se compara la media más y menos la desviación típica. Si dos se solapan, elijo el que haya publicado su última versión más recientemente.

## Opciones

De los 47 de la lista, 7 cumplen el primer requisito. Dos de ellos no cumplen el segundo:

- Barf (https://github.com/opensaucerer/barf): su última versión es de diciembre de 2023.
- Don (https://github.com/abemedia/go-don): su última versión es de octubre de 2025.

Quedan estos cinco, con la fecha de su última versión:

- Goa (https://github.com/goadesign/goa): diciembre de 2026.
- Huma (https://github.com/danielgtaylor/huma): noviembre de 2026.
- Goyave (https://github.com/go-goyave/goyave): octubre de 2026.
- Fuego (https://github.com/go-fuego/fuego): septiembre de 2026.
- NotNet (https://github.com/nottechdm/notnet): mayo de 2026.

## Medidas

He escrito con cada uno la misma ruta, un `GET /status` que responde «ok» en JSON, y la he probado con el mismo test. A Fuego le he quitado el registro de peticiones, porque es el único de los cinco que lo trae activado.

- NotNet: 1444 ± 50 ns
- Huma: 1836 ± 65 ns
- Goyave: 1854 ± 48 ns
- Goa: 2394 ± 75 ns
- Fuego: 6943 ± 445 ns

![Medida de los frameworks](../imgs/framework-api.png)

## Decisión

Uso NotNet, que es el que menos tarda y no se solapa con ninguno.
