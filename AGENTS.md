# Instrucciones para agentes

## Preferencias del repositorio

- Mantener la solución portable, sencilla y de bajo consumo para un homelab doméstico. Preferir Go en el servidor y JavaScript/HTML/CSS nativos en el navegador; justificar cualquier dependencia o servicio adicional.
- Mantener cada juego aislado como paquete/módulo Go, compilado junto con el núcleo en un único ejecutable. Compartir contratos mínimos a través del núcleo; evitar acoplamientos entre juegos, microservicios y plugins dinámicos salvo que se decida explícitamente.
- Priorizar almacenamiento ligero y robusto. SQLite es la opción inicial para reuniones domésticas; considerar su concurrencia real (lecturas paralelas, escrituras serializadas) y medir el patrón esperado antes de cambiar o añadir infraestructura.
- La fase actual es una prueba privada de Yo nunca nunca en el homelab/Tailscale con un teléfono que muestra y avanza las frases. No añadir partidas estructuradas, registro de participantes, puntos ni pantallas adicionales antes de recibir feedback y obtener aprobación explícita del usuario.
- No declarar el prototipo listo para producción ni perseguir refinamiento visual/producto por iniciativa propia; el usuario definirá estándares y alcance después de probarlo en la fiesta.
- No publicar el servicio directamente en Internet. El acceso inmediato puede ser por LAN o Tailscale privado; la integración con el proxy inverso existente para acceso público sigue siendo una tarea futura documentada en `README.md`. No asumir su producto ni alterar su configuración sin alcance explícito.
- Escribir la documentación de producto y arquitectura en español. Registrar supuestos y decisiones pendientes con claridad; preguntar solo por decisiones que cambien el comportamiento o la arquitectura.
- Seguir las convenciones existentes del repositorio, actualizar pruebas/documentación afectadas y ejecutar las verificaciones más acotadas que cubran el cambio. Informar exactamente qué se verificó.
- Para procesar propuestas de `frases-pendientes.json`, seguir `docs/curacion-frases.md`; no publicar frases pendientes sin limpieza, traducción, nivel de picante y validación.

## Commits

- Ningún agente puede crear, modificar, firmar ni publicar commits. Solo una persona humana puede hacer commits.
- No ejecutar `git commit` ni automatizaciones que creen commits. Dejar los cambios en el árbol de trabajo para revisión humana.
