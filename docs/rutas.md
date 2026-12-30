# Rutas del API

El recurso son las puntuaciones de los corredores, que es lo que Alfonso necesita consultar (#51). Todas las respuestas van en JSON, también las de error.

## `GET /puntuaciones/<temporada>?carrera=<nombre>`

Devuelve los corredores que han corrido esa carrera en esa temporada o en las dos anteriores, ordenados de más a menos puntos. Es la ruta que usa la lógica de HU001.

El nombre de la carrera va como parámetro porque puede llevar espacios y barras, como «XCVII PRUEBA CICLISTA ALSASUA / ALTSASU TXIRRINDULA FROGA», y dentro de la ruta se confundiría con otra parte de ella.

- 200: la lista de corredores con sus puntos.
- 400: la temporada no es un número o falta la carrera.
- 404: nadie ha corrido esa carrera en esas temporadas.

## `GET /status`

Responde 200 con «ok» si la aplicación está funcionando (#52).

Las dos rutas usan `GET` porque solo consultan. Los datos salen del ranking de la RFEC, así que Alfonso no tiene que crear, cambiar ni borrar nada.
