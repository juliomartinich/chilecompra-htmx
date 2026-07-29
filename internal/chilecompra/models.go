package chilecompra

// LicitacionesResponse representa la envolvente principal entregada por la API.
type LicitacionesResponse struct {
	Cantidad      int          `json:"Cantidad"`
	FechaCreacion string       `json:"FechaCreacion"`
	Version       string       `json:"Version"`
	Listado       []Licitacion `json:"Listado"`
}

// Licitacion contiene los campos comunes de búsquedas resumidas y de detalle.
// La API puede omitir campos según el tipo de consulta.
type Licitacion struct {
	CodigoExterno string         `json:"CodigoExterno"`
	Nombre        string         `json:"Nombre"`
	CodigoEstado  int            `json:"CodigoEstado"`
	Descripcion   string         `json:"Descripcion"`
	FechaCierre   string         `json:"FechaCierre"`
	Estado        string         `json:"Estado"`
	Comprador     Comprador      `json:"Comprador"`
	Fechas        Fechas         `json:"Fechas"`
	MontoEstimado float64        `json:"MontoEstimado"`
	Moneda        string         `json:"Moneda"`
	Items         ItemsContainer `json:"Items"`
	Adjudicacion  *Adjudicacion  `json:"Adjudicacion"`
}

type Comprador struct {
	CodigoOrganismo string `json:"CodigoOrganismo"`
	NombreOrganismo string `json:"NombreOrganismo"`
	RutUnidad       string `json:"RutUnidad"`
	CodigoUnidad    string `json:"CodigoUnidad"`
	NombreUnidad    string `json:"NombreUnidad"`
	DireccionUnidad string `json:"DireccionUnidad"`
	ComunaUnidad    string `json:"ComunaUnidad"`
	RegionUnidad    string `json:"RegionUnidad"`
}

type Fechas struct {
	FechaCreacion     string `json:"FechaCreacion"`
	FechaPublicacion  string `json:"FechaPublicacion"`
	FechaCierre       string `json:"FechaCierre"`
	FechaAdjudicacion string `json:"FechaAdjudicacion"`
}

type ItemsContainer struct {
	Cantidad int    `json:"Cantidad"`
	Listado  []Item `json:"Listado"`
}

type Item struct {
	Correlativo     int               `json:"Correlativo"`
	CodigoProducto  int               `json:"CodigoProducto"`
	CodigoCategoria string            `json:"CodigoCategoria"`
	Categoria       string            `json:"Categoria"`
	NombreProducto  string            `json:"NombreProducto"`
	Descripcion     string            `json:"Descripcion"`
	UnidadMedida    string            `json:"UnidadMedida"`
	Cantidad        float64           `json:"Cantidad"`
	Adjudicacion    *ItemAdjudicacion `json:"Adjudicacion"`
}

type ItemAdjudicacion struct {
	RutProveedor    string  `json:"RutProveedor"`
	NombreProveedor string  `json:"NombreProveedor"`
	Cantidad        float64 `json:"Cantidad"`
	MontoUnitario   float64 `json:"MontoUnitario"`
}

type Adjudicacion struct {
	Tipo            string  `json:"Tipo"`
	Fecha           string  `json:"Fecha"`
	Numero          string  `json:"Numero"`
	NumeroOferentes int     `json:"NumeroOferentes"`
	Monto           float64 `json:"Monto"`
}
