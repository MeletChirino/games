# Instrucciones para agentes

## Preferencias del repositorio

- Mantener la solución portable, sencilla y de bajo consumo para un homelab doméstico. Preferir Go en el servidor y JavaScript/HTML/CSS nativos en el navegador; justificar cualquier dependencia o servicio adicional.
- Mantener cada juego aislado como paquete/módulo Go, compilado junto con el núcleo en un único ejecutable. Compartir contratos mínimos a través del núcleo; evitar acoplamientos entre juegos, microservicios y plugins dinámicos salvo que se decida explícitamente.
- Priorizar almacenamiento ligero y robusto. SQLite es la opción inicial para reuniones domésticas; considerar su concurrencia real (lecturas paralelas, escrituras serializadas) y medir el patrón esperado antes de cambiar o añadir infraestructura.
- Las primeras versiones muestran la información dinámicamente en los teléfonos de los participantes. No diseñar una pantalla común o pantalla dedicada al anfitrión como requisito. El rol de control y moderación depende del juego; si hace falta, se opera desde un teléfono.
- No publicar el servicio directamente en Internet. La integración con el proxy inverso existente es una tarea futura documentada en `README.md`; no asumir su producto ni alterar su configuración sin alcance explícito.
- Escribir la documentación de producto y arquitectura en español. Registrar supuestos y decisiones pendientes con claridad; preguntar solo por decisiones que cambien el comportamiento o la arquitectura.
- Seguir las convenciones existentes del repositorio, actualizar pruebas/documentación afectadas y ejecutar las verificaciones más acotadas que cubran el cambio. Informar exactamente qué se verificó.

## Commits

- Ningún agente puede crear, modificar, firmar ni publicar commits. Solo una persona humana puede hacer commits.
- No ejecutar `git commit` ni automatizaciones que creen commits. Dejar los cambios en el árbol de trabajo para revisión humana.
