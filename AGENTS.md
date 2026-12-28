# Sin Rencores

Trabaja en la tarjeta de Mise asignada. Consulta las dependencias integradas en main y conserva sus contratos. Entrega una PR pequeña con pruebas, evidencia reproducible y SHA. Nunca apruebes tu propia entrega ni despliegues en la Raspberry desde el runner.

- Go en raíz, React y TypeScript en web/. Un solo ejecutable sirve los recursos compilados y WebSockets. Las salas son efímeras.
- El servidor decide los plazos, los permisos, los votos y las puntuaciones. Separa el dominio del transporte. Prueba los límites de tiempo con reloj controlable.
- Nunca envíes votos individuales, secretos de reconexión ajenos ni autores de preguntas al cliente o a logs. El anfitrión tampoco puede verlos.
- Usa español en la interfaz. Prioriza móvil táctil para jugar y televisión a distancia para observar.
- La primera tarjeta establece make verify y make scenario. Mantén ambos ejecutables desde un clon limpio y amplía el escenario con cada recorrido integrado. CI exige tests en cada PR. No sustituyas verificaciones con simulaciones de éxito.
- La aprobación del plan autoriza desarrollo. No incluye publicar servicios, usar credenciales de producción ni modificar Mise.
- Documentación de referencia: [docs/PRODUCT.md](docs/PRODUCT.md) (alcance y valores iniciales), [docs/GAME_RULES.md](docs/GAME_RULES.md) (reglas, fases y roles), [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) (motor sin red, cola de eventos, reloj inyectable y proyecciones por rol), [docs/PROTOCOL.md](docs/PROTOCOL.md) (endpoints, credenciales, comandos, snapshots, rechazos y reconexión), [docs/UX.md](docs/UX.md) (recorridos, esquemas de móvil y televisión, matriz de visibilidad y accesibilidad), [docs/DEPLOYMENT.md](docs/DEPLOYMENT.md) (contenedor ARM64, túnel HTTP/WebSocket y operación sin desplegar) y [testdata/partidas.json](testdata/partidas.json) junto a [testdata/protocol/alta.json](testdata/protocol/alta.json) (ejemplos legibles desde Go y TypeScript, validados en `make verify`).
