package web

import (
	"errors"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"regexp"
	"strings"
	"time"

	"chilecompra-htmx/internal/chilecompra"
)

type Handler struct {
	api       *chilecompra.Client
	templates *template.Template
}

type PageData struct {
	Title string
}

type SearchData struct {
	Results      []chilecompra.Licitacion
	Count        int
	QuerySummary string
	Error        string
}

var datePattern = regexp.MustCompile(`^\d{8}$`)

func NewHandler(api *chilecompra.Client, templatesDir string) (*Handler, error) {
	funcs := template.FuncMap{
		"money": formatMoney,
		"date":  formatAPIDate,
	}

	t, err := template.New("base").Funcs(funcs).ParseGlob(templatesDir + "/*.html")
	if err != nil {
		return nil, fmt.Errorf("cargando plantillas principales: %w", err)
	}
	if _, err := t.ParseGlob(templatesDir + "/partials/*.html"); err != nil {
		return nil, fmt.Errorf("cargando parciales: %w", err)
	}

	return &Handler{api: api, templates: t}, nil
}

func (h *Handler) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /", h.home)
	mux.HandleFunc("GET /licitaciones", h.searchLicitaciones)
        mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("./static"))))
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		_, _ = w.Write([]byte("ok"))
	})
	return logging(recoverer(mux))
}

func (h *Handler) home(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	h.render(w, "index.html", PageData{Title: "Explorador ChileCompra"})
}

func (h *Handler) searchLicitaciones(w http.ResponseWriter, r *http.Request) {
	codigo := strings.TrimSpace(r.URL.Query().Get("codigo"))
	fecha := strings.TrimSpace(r.URL.Query().Get("fecha"))
	estado := strings.TrimSpace(r.URL.Query().Get("estado"))
	organismo := strings.TrimSpace(r.URL.Query().Get("organismo"))

	if fecha != "" && !datePattern.MatchString(fecha) {
		h.render(w, "results.html", SearchData{Error: "La fecha debe tener formato ddmmaaaa, por ejemplo 28072026."})
		return
	}

	if codigo == "" && fecha == "" && estado == "activas" {
		// válido: la API acepta búsqueda de licitaciones activas sin fecha.
	} else if codigo == "" && fecha == "" {
		h.render(w, "results.html", SearchData{Error: "Indica un código, una fecha o selecciona el estado Activas."})
		return
	}

	result, err := h.api.BuscarLicitaciones(r.Context(), chilecompra.BuscarLicitacionesParams{
		Codigo:          codigo,
		Fecha:           fecha,
		Estado:          estado,
		CodigoOrganismo: organismo,
	})
	if err != nil {
		message := "No fue posible consultar ChileCompra."
		if errors.Is(err, chilecompra.ErrMissingTicket) {
			message = "Falta configurar CHILECOMPRA_TICKET en el entorno. Revisa el README."
		}
		log.Printf("consulta licitaciones: %v", err)
		h.render(w, "results.html", SearchData{Error: message})
		return
	}

	h.render(w, "results.html", SearchData{
		Results:      result.Listado,
		Count:        result.Cantidad,
		QuerySummary: buildSummary(codigo, fecha, estado, organismo),
	})
}

func (h *Handler) render(w http.ResponseWriter, name string, data any) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := h.templates.ExecuteTemplate(w, name, data); err != nil {
		log.Printf("renderizando %s: %v", name, err)
	}
}

func buildSummary(codigo, fecha, estado, organismo string) string {
	parts := make([]string, 0, 4)
	if codigo != "" {
		parts = append(parts, "código "+codigo)
	}
	if fecha != "" {
		parts = append(parts, "fecha "+fecha)
	}
	if estado != "" {
		parts = append(parts, "estado "+estado)
	}
	if organismo != "" {
		parts = append(parts, "organismo "+organismo)
	}
	return strings.Join(parts, " · ")
}

func formatMoney(value float64) string {
	return fmt.Sprintf("$ %.0f", value)
}

func formatAPIDate(value string) string {
	if value == "" {
		return "—"
	}
	layouts := []string{"2006-01-02T15:04:05", "2006-01-02 15:04:05", time.RFC3339}
	for _, layout := range layouts {
		if t, err := time.Parse(layout, value); err == nil {
			return t.Format("02-01-2006 15:04")
		}
	}
	return value
}
