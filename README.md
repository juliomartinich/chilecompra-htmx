# Explorador ChileCompra con Go + HTMX

Proyecto inicial para consultar licitaciones de la API pública de Mercado Público y mostrar los resultados mediante fragmentos HTML renderizados en el servidor.

## Requisitos

- Go 1.22 o superior.
- Un ticket de la API de Mercado Público.
- Conexión a internet para HTMX desde CDN y para consultar la API.

## 1. Obtener el ticket

Solicítalo en el sitio oficial de la API de Mercado Público, usando la opción **Solicitud de Ticket**.

## 2. Configurar y ejecutar

En macOS o Linux:

```bash
cd chilecompra-htmx
export CHILECOMPRA_TICKET="TU-TICKET-AQUI"
go run ./cmd/server
```

Luego abre:

```text
http://localhost:8080
```

También puedes establecer otro puerto:

```bash
PORT=9090 CHILECOMPRA_TICKET="TU-TICKET" go run ./cmd/server
```

## Consultas implementadas

- Por código de licitación.
- Por fecha en formato `ddmmaaaa`.
- Por estado.
- Por código de organismo.
- Licitaciones activas sin fecha.

## Estructura

```text
cmd/server/main.go             arranque del servidor
internal/chilecompra/client.go cliente HTTP de ChileCompra
internal/chilecompra/models.go estructuras JSON
internal/web/handler.go        handlers y renderizado
internal/web/middleware.go     logging y recuperación de panic
templates/                     páginas y fragmentos HTMX
static/app.css                 estilos
```

## Comandos útiles

```bash
make run
make fmt
make test
```

## Nota sobre la API

La API exige un ticket. No lo guardes en Git ni lo escribas directamente en el código fuente. La cobertura y disponibilidad de los datos dependen del servicio oficial de ChileCompra.
