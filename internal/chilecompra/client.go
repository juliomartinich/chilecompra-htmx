package chilecompra

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

var ErrMissingTicket = errors.New("falta configurar CHILECOMPRA_TICKET")

type HTTPDoer interface {
	Do(req *http.Request) (*http.Response, error)
}

type Client struct {
	baseURL    string
	ticket     string
	httpClient HTTPDoer
}

func NewClient(baseURL, ticket string, httpClient HTTPDoer) *Client {
	return &Client{
		baseURL:    strings.TrimRight(baseURL, "/"),
		ticket:     strings.TrimSpace(ticket),
		httpClient: httpClient,
	}
}

type BuscarLicitacionesParams struct {
	Codigo          string
	Fecha           string // ddmmaaaa
	Estado          string
	CodigoOrganismo string
	CodigoProveedor string
}

func (c *Client) BuscarLicitaciones(ctx context.Context, p BuscarLicitacionesParams) (*LicitacionesResponse, error) {
	if c.ticket == "" {
		return nil, ErrMissingTicket
	}

	endpoint, err := url.Parse(c.baseURL + "/licitaciones.json")
	if err != nil {
		return nil, fmt.Errorf("construyendo URL: %w", err)
	}

	q := endpoint.Query()
	q.Set("ticket", c.ticket)
	setIfNotEmpty(q, "codigo", p.Codigo)
	setIfNotEmpty(q, "fecha", p.Fecha)
	setIfNotEmpty(q, "estado", p.Estado)
	setIfNotEmpty(q, "CodigoOrganismo", p.CodigoOrganismo)
	setIfNotEmpty(q, "CodigoProveedor", p.CodigoProveedor)
	endpoint.RawQuery = q.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("creando solicitud: %w", err)
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "chilecompra-htmx/0.1")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("consultando ChileCompra: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 10<<20))
	if err != nil {
		return nil, fmt.Errorf("leyendo respuesta: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("ChileCompra respondió HTTP %d: %s", resp.StatusCode, compact(body, 300))
	}

	var result LicitacionesResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("decodificando JSON: %w", err)
	}
	return &result, nil
}

func setIfNotEmpty(q url.Values, key, value string) {
	if strings.TrimSpace(value) != "" {
		q.Set(key, strings.TrimSpace(value))
	}
}

func compact(b []byte, max int) string {
	s := strings.Join(strings.Fields(string(b)), " ")
	if len(s) > max {
		return s[:max] + "…"
	}
	return s
}
