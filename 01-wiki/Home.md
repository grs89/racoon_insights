# 📚 Base de Conocimiento y Wiki Oficial — Racoon

Bienvenido a la documentación técnica oficial de **Racoon (Cloud Health & Incident Monitor)**. Este espacio centraliza las guías de arquitectura, instalación, operación, seguridad y desarrollo del proyecto.

---

## 🗺️ Mapa de Navegación de la Wiki

| Documento | Descripción Técnica | Audiencia Principal |
| :--- | :--- | :--- |
| [🚀 Onboarding.md](./Onboarding.md) | **Guía de inducción paso a paso para desarrolladores junior**, conceptos clave, analogías y roadmap de lectura. | Desarrolladores Junior / Nuevas Incorporaciones |
| [🏗️ Architecture.md](./Architecture.md) | Detalle de los componentes de 3 capas, flujo de datos, diagramas Mermaid con clases de color y modelo de base de datos. | Arquitectos / Ingenieros Senior |
| [⚙️ Installation.md](./Installation.md) | Procedimiento de despliegue contenerizado con Docker Compose, requisitos de sistema y troubleshooting. | DevOps / SRE / Desarrolladores |
| [🌟 Features.md](./Features.md) | Catálogo de capacidades del sistema: scrapers multi-nube, motor de alertas, geolocalización y tema Día/Noche. | Product Owners / Desarrolladores |
| [📖 Usage-Guide.md](./Usage-Guide.md) | Manual operativo de la interfaz web, configuración de canales de notificación y consulta de historial. | Operadores / Administradores |
| [🛡️ Security-and-Privacy.md](./Security-and-Privacy.md) | Políticas de seguridad, protección Anti-SSRF en 2 capas, enmascaramiento de secretos y CloudEvents v1.0. | Seguridad / DevSecOps |
| [🌐 Bilingual-Support.md](./Bilingual-Support.md) | Estándares de internacionalización y arquitectura de soporte trilingüe (ES, EN, PT). | Traductores / Frontend Devs |
| [🔧 Variables.md](./Variables.md) | Diccionario exhaustivo de variables de entorno de infraestructura, puertos y base de datos. | DevOps / SRE |
| [🧠 Active-Context.md](./Active-Context.md) | Memoria cognitiva persistente del proyecto, decisiones críticas (ADR), estado actual y tareas pendientes. | Asistentes de IA / Core Team |

---

## 💡 Filosofía de Ingeniería
1. **Zero-Config Onboarding:** Todo el sistema se inicia y configura visualmente desde la interfaz web sin requerir archivos `.env` manuales previos.
2. **Security by Design:** Contenedores sin privilegios (`non-root`), proxy perimetral Nginx `:ro`, y validación Anti-SSRF en todas las integraciones salientes.
3. **Junior-Friendly:** Código limpio, tipado estricto (Go + TypeScript), comentarios explicativos y documentación exhaustiva sin jerga ambigua.
