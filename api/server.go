package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"streaming.evaluacion/catalog"
	"streaming.evaluacion/domain"
	"streaming.evaluacion/streaming"
)

// ServidorAPI encapsula las dependencias del servicio HTTP orientado a objetos.
type ServidorAPI struct {
	repo  *catalog.RepositorioCatalogo
	motor *streaming.MotorStreaming
	mux   *http.ServeMux
}

func NuevoServidorAPI(repo *catalog.RepositorioCatalogo, motor *streaming.MotorStreaming) *ServidorAPI {
	s := &ServidorAPI{
		repo:  repo,
		motor: motor,
		mux:   http.NewServeMux(),
	}
	s.registrarRutas()
	return s
}

func (s *ServidorAPI) Handler() http.Handler {
	return s.mux
}

type respuestaJSON struct {
	OK    bool   `json:"ok"`
	Error string `json:"error,omitempty"`
	Data  any    `json:"data,omitempty"`
}

func escribirJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func (s *ServidorAPI) registrarRutas() {
	// 1. Health check
	s.mux.HandleFunc("GET /health", s.handleHealth)
	// 2. Listar / filtrar catálogo
	s.mux.HandleFunc("GET /media", s.handleListarMedia)
	// 3. Crear película o serie
	s.mux.HandleFunc("POST /media", s.handleCrearMedia)
	// 4. Obtener contenido por ID
	s.mux.HandleFunc("GET /media/{id}", s.handleObtenerMedia)
	// 5. Reproducir contenido (polimorfismo + channel)
	s.mux.HandleFunc("POST /stream/{id}/play", s.handleReproducirMedia)
	// 6. Crear perfil de usuario
	s.mux.HandleFunc("POST /users", s.handleCrearUsuario)
	// 7. Alternar favorito de usuario
	s.mux.HandleFunc("POST /users/{id}/favorites/{mediaId}", s.handleToggleFavorito)
	// 8. Guardar progreso de visualización
	s.mux.HandleFunc("POST /users/{id}/progress", s.handleGuardarProgreso)
	// 9. Consultar progreso de usuario, listar usuarios y listar eventos
	s.mux.HandleFunc("GET /users/{id}/progress", s.handleObtenerProgreso)
	s.mux.HandleFunc("GET /users", s.handleListarUsuarios)
	s.mux.HandleFunc("GET /events", s.handleListarEventos)
}

type mediaDTO struct {
	ID             string   `json:"id"`
	Tipo           string   `json:"tipo"`
	Titulo         string   `json:"titulo"`
	DuracionMin    int      `json:"duracion_min"`
	Generos        []string `json:"generos"`
	Reproducciones int      `json:"reproducciones"`
	Director       string   `json:"director,omitempty"`
	Temporadas     int      `json:"temporadas,omitempty"`
	Episodios      int      `json:"episodios,omitempty"`
}

func serializarMedia(item domain.Reproducible) mediaDTO {
	dto := mediaDTO{
		ID:             item.GetID(),
		Tipo:           item.TipoContenido(),
		Titulo:         item.GetTitulo(),
		DuracionMin:    0,
		Generos:        nil,
		Reproducciones: 0,
	}

	switch v := item.(type) {
	case *domain.Pelicula:
		dto.DuracionMin = v.GetDuracionMin()
		dto.Generos = v.GetGeneros()
		dto.Reproducciones = v.GetReproducciones()
		dto.Director = v.GetDirector()
	case *domain.Serie:
		dto.DuracionMin = v.GetDuracionMin()
		dto.Generos = v.GetGeneros()
		dto.Reproducciones = v.GetReproducciones()
		dto.Temporadas = v.GetTemporadas()
		dto.Episodios = v.GetEpisodios()
	}
	return dto
}

// GET /health
func (s *ServidorAPI) handleHealth(w http.ResponseWriter, r *http.Request) {
	_ = r
	escribirJSON(w, http.StatusOK, respuestaJSON{
		OK: true,
		Data: map[string]string{
			"servicio": "StreamOOP API",
			"estado":   "activo",
		},
	})
}

// GET /media?tipo=pelicula&genero=drama
func (s *ServidorAPI) handleListarMedia(w http.ResponseWriter, r *http.Request) {
	tipoParam := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("tipo")))
	generoParam := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("genero")))

	var filtros []catalog.FiltroMedia
	if tipoParam != "" {
		filtros = append(filtros, func(m domain.Reproducible) bool {
			return strings.ToLower(m.TipoContenido()) == tipoParam
		})
	}
	if generoParam != "" {
		filtros = append(filtros, func(m domain.Reproducible) bool {
			var generos []string
			switch v := m.(type) {
			case *domain.Pelicula:
				generos = v.GetGeneros()
			case *domain.Serie:
				generos = v.GetGeneros()
			}
			for _, g := range generos {
				if strings.ToLower(g) == generoParam {
					return true
				}
			}
			return false
		})
	}

	encontrados := s.repo.BuscarConFiltros(filtros...)
	dtos := make([]mediaDTO, 0, len(encontrados))
	for _, item := range encontrados {
		dtos = append(dtos, serializarMedia(item))
	}

	escribirJSON(w, http.StatusOK, respuestaJSON{
		OK:   true,
		Data: dtos,
	})
}

type crearMediaRequest struct {
	Tipo        string   `json:"tipo"`
	Titulo      string   `json:"titulo"`
	DuracionMin int      `json:"duracion_min"`
	Generos     []string `json:"generos"`
	Director    string   `json:"director"`
	Temporadas  int      `json:"temporadas"`
	Episodios   int      `json:"episodios"`
}

// POST /media
func (s *ServidorAPI) handleCrearMedia(w http.ResponseWriter, r *http.Request) {
	var req crearMediaRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		escribirJSON(w, http.StatusBadRequest, respuestaJSON{OK: false, Error: "JSON inválido"})
		return
	}

	id := s.repo.GenerarID()
	var item domain.Reproducible
	var err error

	switch strings.ToLower(strings.TrimSpace(req.Tipo)) {
	case "pelicula":
		item, err = domain.NuevaPelicula(id, req.Titulo, req.Director, req.DuracionMin, req.Generos)
	case "serie":
		item, err = domain.NuevaSerie(id, req.Titulo, req.DuracionMin, req.Temporadas, req.Episodios, req.Generos)
	default:
		escribirJSON(w, http.StatusBadRequest, respuestaJSON{OK: false, Error: "tipo debe ser 'pelicula' o 'serie'"})
		return
	}

	if err != nil {
		escribirJSON(w, http.StatusBadRequest, respuestaJSON{OK: false, Error: err.Error()})
		return
	}

	if err := s.repo.RegistrarMedia(item); err != nil {
		escribirJSON(w, http.StatusInternalServerError, respuestaJSON{OK: false, Error: err.Error()})
		return
	}

	escribirJSON(w, http.StatusCreated, respuestaJSON{
		OK:   true,
		Data: serializarMedia(item),
	})
}

// GET /media/{id}
func (s *ServidorAPI) handleObtenerMedia(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	item, err := s.repo.ObtenerMedia(id)
	if err != nil {
		if errors.Is(err, catalog.ErrContenidoNoEncontrado) {
			escribirJSON(w, http.StatusNotFound, respuestaJSON{OK: false, Error: err.Error()})
			return
		}
		escribirJSON(w, http.StatusBadRequest, respuestaJSON{OK: false, Error: err.Error()})
		return
	}

	escribirJSON(w, http.StatusOK, respuestaJSON{
		OK:   true,
		Data: serializarMedia(item),
	})
}

type playRequest struct {
	UserID  string `json:"user_id"`
	Calidad string `json:"calidad"`
}

// POST /stream/{id}/play
func (s *ServidorAPI) handleReproducirMedia(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req playRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		escribirJSON(w, http.StatusBadRequest, respuestaJSON{OK: false, Error: "JSON inválido"})
		return
	}
	if strings.TrimSpace(req.Calidad) == "" {
		req.Calidad = "HD"
	}

	item, err := s.repo.ObtenerMedia(id)
	if err != nil {
		escribirJSON(w, http.StatusNotFound, respuestaJSON{OK: false, Error: err.Error()})
		return
	}

	manifestURL, bitrate, err := item.Reproducir(req.Calidad)
	if err != nil {
		escribirJSON(w, http.StatusBadRequest, respuestaJSON{OK: false, Error: err.Error()})
		return
	}

	_ = s.motor.PublicarEvento(req.UserID, item.GetID(), "PLAY", "Calidad "+strings.ToUpper(req.Calidad))

	escribirJSON(w, http.StatusOK, respuestaJSON{
		OK: true,
		Data: map[string]any{
			"media_id":     item.GetID(),
			"titulo":       item.GetTitulo(),
			"manifest_url": manifestURL,
			"bitrate_kbps": bitrate,
		},
	})
}

type crearUsuarioRequest struct {
	Nombre string `json:"nombre"`
}

// POST /users
func (s *ServidorAPI) handleCrearUsuario(w http.ResponseWriter, r *http.Request) {
	var req crearUsuarioRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || strings.TrimSpace(req.Nombre) == "" {
		escribirJSON(w, http.StatusBadRequest, respuestaJSON{OK: false, Error: "nombre es obligatorio"})
		return
	}

	perfil := s.repo.CrearPerfil(req.Nombre)
	escribirJSON(w, http.StatusCreated, respuestaJSON{
		OK: true,
		Data: map[string]any{
			"id":        perfil.GetID(),
			"nombre":    perfil.GetNombre(),
			"favoritos": perfil.ObtenerFavoritos(),
		},
	})
}

// POST /users/{id}/favorites/{mediaId}
func (s *ServidorAPI) handleToggleFavorito(w http.ResponseWriter, r *http.Request) {
	userID := r.PathValue("id")
	mediaID := r.PathValue("mediaId")

	perfil, err := s.repo.ObtenerPerfil(userID)
	if err != nil {
		escribirJSON(w, http.StatusNotFound, respuestaJSON{OK: false, Error: err.Error()})
		return
	}
	if _, err := s.repo.ObtenerMedia(mediaID); err != nil {
		escribirJSON(w, http.StatusNotFound, respuestaJSON{OK: false, Error: err.Error()})
		return
	}

	esFavorito := perfil.AlternarFavorito(mediaID)
	escribirJSON(w, http.StatusOK, respuestaJSON{
		OK: true,
		Data: map[string]any{
			"user_id":     perfil.GetID(),
			"media_id":    mediaID,
			"es_favorito": esFavorito,
			"favoritos":   perfil.ObtenerFavoritos(),
		},
	})
}

type progresoRequest struct {
	MediaID string `json:"media_id"`
	Minuto  int    `json:"minuto"`
}

// POST /users/{id}/progress
func (s *ServidorAPI) handleGuardarProgreso(w http.ResponseWriter, r *http.Request) {
	userID := r.PathValue("id")
	perfil, err := s.repo.ObtenerPerfil(userID)
	if err != nil {
		escribirJSON(w, http.StatusNotFound, respuestaJSON{OK: false, Error: err.Error()})
		return
	}

	var req progresoRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || strings.TrimSpace(req.MediaID) == "" {
		escribirJSON(w, http.StatusBadRequest, respuestaJSON{OK: false, Error: "media_id es obligatorio"})
		return
	}

	perfil.GuardarProgreso(req.MediaID, req.Minuto)
	_ = s.motor.PublicarEvento(userID, req.MediaID, "PROGRESS", "Minuto guardado")

	escribirJSON(w, http.StatusOK, respuestaJSON{
		OK: true,
		Data: map[string]any{
			"user_id":  perfil.GetID(),
			"progreso": perfil.ObtenerProgreso(),
		},
	})
}

// GET /users/{id}/progress
func (s *ServidorAPI) handleObtenerProgreso(w http.ResponseWriter, r *http.Request) {
	userID := r.PathValue("id")
	perfil, err := s.repo.ObtenerPerfil(userID)
	if err != nil {
		escribirJSON(w, http.StatusNotFound, respuestaJSON{OK: false, Error: err.Error()})
		return
	}

	escribirJSON(w, http.StatusOK, respuestaJSON{
		OK: true,
		Data: map[string]any{
			"user_id":  perfil.GetID(),
			"nombre":   perfil.GetNombre(),
			"progreso": perfil.ObtenerProgreso(),
		},
	})
}

// GET /users
func (s *ServidorAPI) handleListarUsuarios(w http.ResponseWriter, r *http.Request) {
	_ = r
	perfiles := s.repo.ListarPerfiles()
	usuarios := make([]map[string]any, 0, len(perfiles))

	for _, perfil := range perfiles {
		usuarios = append(usuarios, map[string]any{
			"id":        perfil.GetID(),
			"nombre":    perfil.GetNombre(),
			"favoritos": perfil.ObtenerFavoritos(),
			"progreso":  perfil.ObtenerProgreso(),
		})
	}

	escribirJSON(w, http.StatusOK, respuestaJSON{
		OK:   true,
		Data: usuarios,
	})
}

// GET /events
func (s *ServidorAPI) handleListarEventos(w http.ResponseWriter, r *http.Request) {
	_ = r
	escribirJSON(w, http.StatusOK, respuestaJSON{
		OK:   true,
		Data: s.motor.ObtenerEventos(),
	})
}
