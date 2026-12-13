package domain

import (
	"errors"
	"fmt"
	"strings"
)

// Regla de exportación:
// - Identificadores en MAYÚSCULA son exportados (accesibles desde otros paquetes).
// - Identificadores en minúscula son privados al paquete domain.

// Errores centinela exportados para manejo de errores explícito.
var (
	ErrTituloVacio        = errors.New("el título no puede estar vacío")
	ErrDuracionInvalida   = errors.New("la duración debe ser mayor a 0 minutos")
	ErrCalidadNoSoportada = errors.New("calidad de video no soportada")
)

// CalidadesDisponibles es un ARRAY de tamaño fijo (4 elementos).
var CalidadesDisponibles = [4]string{"SD", "HD", "FHD", "4K"}

// calidadesValidas se inicializa en init() para búsquedas rápidas.
var calidadesValidas map[string]bool

// La función init se ejecuta automáticamente al cargar el paquete domain,
// antes que main().
func init() {
	calidadesValidas = make(map[string]bool, len(CalidadesDisponibles))
	for _, c := range CalidadesDisponibles {
		calidadesValidas[c] = true
	}
}

// Reproducible define el contrato polimórfico para cualquier contenido reproducible.
type Reproducible interface {
	GetID() string
	GetTitulo() string
	Reproducir(calidad string) (manifestURL string, bitrateKbps int, err error)
	TipoContenido() string
}

// BaseMedia representa el estado común encapsulado de un contenido multimedia.
type BaseMedia struct {
	id             string
	titulo         string
	duracionMin    int
	generos        []string // SLICE dinámico de géneros
	reproducciones int
}

// NuevaBaseMedia es una función constructora que valida y retorna puntero + error.
func NuevaBaseMedia(id, titulo string, duracionMin int, generos []string) (*BaseMedia, error) {
	tituloLimpio := strings.TrimSpace(titulo)
	if tituloLimpio == "" {
		return nil, ErrTituloVacio
	}
	if duracionMin <= 0 {
		return nil, ErrDuracionInvalida
	}

	// Copia defensiva del slice para evitar mutaciones externas no controladas.
	copiaGeneros := make([]string, len(generos))
	copy(copiaGeneros, generos)

	return &BaseMedia{
		id:          id,
		titulo:      tituloLimpio,
		duracionMin: duracionMin,
		generos:     copiaGeneros,
	}, nil
}

// --- GETTERS Y SETTERS (Encapsulación) ---

func (b *BaseMedia) GetID() string {
	return b.id
}

func (b *BaseMedia) GetTitulo() string {
	return b.titulo
}

func (b *BaseMedia) SetTitulo(nuevoTitulo string) error {
	limpio := strings.TrimSpace(nuevoTitulo)
	if limpio == "" {
		return ErrTituloVacio
	}
	b.titulo = limpio
	return nil
}

func (b *BaseMedia) GetDuracionMin() int {
	return b.duracionMin
}

func (b *BaseMedia) SetDuracionMin(minutos int) error {
	if minutos <= 0 {
		return ErrDuracionInvalida
	}
	b.duracionMin = minutos
	return nil
}

func (b *BaseMedia) GetGeneros() []string {
	out := make([]string, len(b.generos))
	copy(out, b.generos)
	return out
}

func (b *BaseMedia) AgregarGeneros(nuevos ...string) {
	for _, g := range nuevos {
		gTrim := strings.TrimSpace(g)
		if gTrim != "" {
			b.generos = append(b.generos, gTrim)
		}
	}
}

func (b *BaseMedia) GetReproducciones() int {
	return b.reproducciones
}

// IncrementarReproducciones usa puntero para mutar el contador interno.
func (b *BaseMedia) IncrementarReproducciones() {
	b.reproducciones++
}

// CalcularBitrate usa RETORNO MÚLTIPLE NOMBRADO y estructura condicional switch.
func CalcularBitrate(calidad string) (bitrateKbps int, err error) {
	calidadUpper := strings.ToUpper(strings.TrimSpace(calidad))
	if !calidadesValidas[calidadUpper] {
		return 0, fmt.Errorf("%w: %s", ErrCalidadNoSoportada, calidad)
	}

	switch calidadUpper {
	case "SD":
		bitrateKbps = 1200
	case "HD":
		bitrateKbps = 3500
	case "FHD":
		bitrateKbps = 6500
	case "4K":
		bitrateKbps = 15000
	default:
		err = ErrCalidadNoSoportada
	}
	return
}

// Pelicula INCRUSTA BaseMedia (composición/herencia en Go).
type Pelicula struct {
	BaseMedia
	director string
}

func NuevaPelicula(id, titulo, director string, duracionMin int, generos []string) (*Pelicula, error) {
	base, err := NuevaBaseMedia(id, titulo, duracionMin, generos)
	if err != nil {
		return nil, err
	}
	return &Pelicula{
		BaseMedia: *base,
		director:  strings.TrimSpace(director),
	}, nil
}

func (p *Pelicula) GetDirector() string {
	return p.director
}

func (p *Pelicula) TipoContenido() string {
	return "pelicula"
}

// Reproducir implementa Reproducible sobre *Pelicula (polimorfismo).
func (p *Pelicula) Reproducir(calidad string) (string, int, error) {
	bitrate, err := CalcularBitrate(calidad)
	if err != nil {
		return "", 0, err
	}
	p.IncrementarReproducciones()
	url := fmt.Sprintf("https://cdn.streamoop.local/movies/%s/%s/master.m3u8", p.GetID(), strings.ToUpper(calidad))
	return url, bitrate, nil
}

// Serie INCRUSTA BaseMedia y agrega temporadas y episodios.
type Serie struct {
	BaseMedia
	temporadas int
	episodios  int
}

func NuevaSerie(id, titulo string, duracionEpisodioMin, temporadas, episodios int, generos []string) (*Serie, error) {
	base, err := NuevaBaseMedia(id, titulo, duracionEpisodioMin, generos)
	if err != nil {
		return nil, err
	}
	if temporadas <= 0 {
		temporadas = 1
	}
	if episodios <= 0 {
		episodios = 1
	}
	return &Serie{
		BaseMedia:  *base,
		temporadas: temporadas,
		episodios:  episodios,
	}, nil
}

func (s *Serie) GetTemporadas() int {
	return s.temporadas
}

func (s *Serie) GetEpisodios() int {
	return s.episodios
}

func (s *Serie) TipoContenido() string {
	return "serie"
}

func (s *Serie) Reproducir(calidad string) (string, int, error) {
	bitrate, err := CalcularBitrate(calidad)
	if err != nil {
		return "", 0, err
	}
	s.IncrementarReproducciones()
	url := fmt.Sprintf("https://cdn.streamoop.local/series/%s/s01e01/%s/master.m3u8", s.GetID(), strings.ToUpper(calidad))
	return url, bitrate, nil
}

// ResumenCatalogo demuestra el IDENTIFICADOR VACÍO (_) descartando el segundo valor de retorno.
func ResumenCatalogo(items []Reproducible) int {
	total := 0
	for idx, item := range items {
		_ = idx
		if item != nil {
			total++
		}
	}
	return total
}
