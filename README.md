# SnippetBox

## English

### Project Summary
SnippetBox is a web application built with Go to create, view, and manage text snippets. It includes user authentication, session management, server-side form validation, and HTML template rendering.

### Technologies Used
- Go (Golang)
- MySQL
- HTML templates
- CSS and JavaScript for static assets
- Embedded static/template files with Go `embed`
- Main Go libraries:
  - `github.com/julienschmidt/httprouter` (routing)
  - `github.com/justinas/alice` (middleware chaining)
  - `github.com/alexedwards/scs/v2` and `mysqlstore` (sessions)
  - `github.com/go-playground/form/v4` (form decoding)
  - `golang.org/x/crypto/bcrypt` (password hashing)

### Project Structure
- `/cmd/web` → main web application entrypoint, routes, handlers, middleware, templates setup
- `/internal/models` → database models and data access logic for snippets and users
- `/internal/validator` → reusable validation helpers
- `/ui/html` → HTML templates (pages and partials)
- `/ui/static` → static files (CSS, JavaScript, images)
- `/ui/efs.go` → embedded filesystem definition for UI assets
- `/go.mod` and `/go.sum` → Go module dependencies

---

## Español

### Resumen del Proyecto
SnippetBox es una aplicación web construida con Go para crear, ver y gestionar fragmentos de texto (snippets). Incluye autenticación de usuarios, manejo de sesiones, validación de formularios en el servidor y renderizado de plantillas HTML.

### Tecnologías Usadas
- Go (Golang)
- MySQL
- Plantillas HTML
- CSS y JavaScript para recursos estáticos
- Archivos estáticos y plantillas embebidos con Go `embed`
- Librerías principales de Go:
  - `github.com/julienschmidt/httprouter` (enrutamiento)
  - `github.com/justinas/alice` (encadenamiento de middlewares)
  - `github.com/alexedwards/scs/v2` y `mysqlstore` (sesiones)
  - `github.com/go-playground/form/v4` (decodificación de formularios)
  - `golang.org/x/crypto/bcrypt` (hash de contraseñas)

### Estructura del Proyecto
- `/cmd/web` → punto de entrada de la app web, rutas, handlers, middlewares y configuración de plantillas
- `/internal/models` → modelos de base de datos y lógica de acceso a datos para snippets y usuarios
- `/internal/validator` → utilidades de validación reutilizables
- `/ui/html` → plantillas HTML (páginas y parciales)
- `/ui/static` → archivos estáticos (CSS, JavaScript, imágenes)
- `/ui/efs.go` → definición del sistema de archivos embebido para recursos UI
- `/go.mod` y `/go.sum` → dependencias del módulo Go
