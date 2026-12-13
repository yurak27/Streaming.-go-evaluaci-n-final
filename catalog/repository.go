package catalog

import (
	"errors"
	"fmt"
	"strings"
	"sync"

	"streaming.evaluacion/domain"

	// Incorporación de módulo externo con ALIAS DE PAQUETE.
	uuidpkg "github.com/google/uuid"
)

var (
	ErrContenidoNoEncontrado = errors.New("contenido no encontrado en el catálogo")
	ErrPerfilNoEncontrado    = errors.New("perfil de usuario no encontrado")
)

// FiltroMedia es un TIPO FUNCIÓN (función de primera clase / predicado).
type FiltroMedia func(domain.Reproducible) bool

// PerfilUsuario encapsula favoritos (MAP) y progreso de reproducción (MAP).
type PerfilUsuario struct {
	id        string
	nombre    string
	favoritos map[string]bool // MAP: mediaID -> esFavorito
	progreso  map[string]int  // MAP: mediaID -> minutoActual
}

func NuevoPerfilUsuario(id, nombre string) *PerfilUsuario {
	return &PerfilUsuario{
		id:        id,
		nombre:    strings.TrimSpace(nombre),
		favoritos: make(map[string]bool),
		progreso:  make(map[string]int),
	}
}

func (u *PerfilUsuario) GetID() string {
	return u.id
}

func (u *PerfilUsuario) GetNombre() string {
	return u.nombre
}

func (u *PerfilUsuario) SetNombre(nombre string) {
	if limpio := strings.TrimSpace(nombre); limpio != "" {
		u.nombre = limpio
	}
}

func (u *PerfilUsuario) AlternarFavorito(mediaID string) bool {
	actual := u.favoritos[mediaID]
	nuevoEstado := !actual
	u.favoritos[mediaID] = nuevoEstado
	return nuevoEstado
}

func (u *PerfilUsuario) ObtenerFavoritos() []string {
	lista := make([]string, 0, len(u.favoritos))
	for id, fav := range u.favoritos {
		if fav {
			lista = append(lista, id)
		}
	}
	return lista
}

func (u *PerfilUsuario) GuardarProgreso(mediaID string, minuto int) {
	if minuto < 0 {
		minuto = 0
	}
	u.progreso[mediaID] = minuto
}

func (u *PerfilUsuario) ObtenerProgreso() map[string]int {
	copia := make(map[string]int, len(u.progreso))
	for k, v := range u.progreso {
		copia[k] = v
	}
	return copia
}

// RepositorioCatalogo administra el catálogo y perfiles de forma concurrente segura.
type RepositorioCatalogo struct {
	mu       sync.RWMutex
	media    map[string]domain.Reproducible // MAP de ID -> interfaz Reproducible
	perfiles map[string]*PerfilUsuario      // MAP de userID -> puntero a PerfilUsuario
}

func NuevoRepositorioCatalogo() *RepositorioCatalogo {
	return &RepositorioCatalogo{
		media:    make(map[string]domain.Reproducible),
		perfiles: make(map[string]*PerfilUsuario),
	}
}

func (r *RepositorioCatalogo) GenerarID() string {
	return uuidpkg.NewString()
}

func (r *RepositorioCatalogo) RegistrarMedia(item domain.Reproducible) error {
	if item == nil {
		return errors.New("no se puede registrar contenido nulo")
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.media[item.GetID()] = item
	return nil
}

func (r *RepositorioCatalogo) ObtenerMedia(id string) (domain.Reproducible, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	item, existe := r.media[id]
	if !existe {
		return nil, fmt.Errorf("%w: %s", ErrContenidoNoEncontrado, id)
	}
	return item, nil
}

// BuscarConFiltros aplica cero o más funciones FiltroMedia (variádica + funciones como valor).
func (r *RepositorioCatalogo) BuscarConFiltros(filtros ...FiltroMedia) []domain.Reproducible {
	r.mu.RLock()
	defer r.mu.RUnlock()

	resultado := make([]domain.Reproducible, 0)
	for _, item := range r.media {
		cumpleTodos := true
		for _, fn := range filtros {
			if fn != nil && !fn(item) {
				cumpleTodos = false
				break
			}
		}
		if cumpleTodos {
			resultado = append(resultado, item)
		}
	}
	return resultado
}

func (r *RepositorioCatalogo) CrearPerfil(nombre string) *PerfilUsuario {
	r.mu.Lock()
	defer r.mu.Unlock()

	id := r.GenerarID()
	perfil := NuevoPerfilUsuario(id, nombre)
	r.perfiles[id] = perfil
	return perfil
}

func (r *RepositorioCatalogo) ObtenerPerfil(userID string) (*PerfilUsuario, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	perfil, ok := r.perfiles[userID]
	if !ok {
		return nil, fmt.Errorf("%w: %s", ErrPerfilNoEncontrado, userID)
	}
	return perfil, nil
}

func (r *RepositorioCatalogo) ListarPerfiles() []*PerfilUsuario {
	r.mu.RLock()
	defer r.mu.RUnlock()

	lista := make([]*PerfilUsuario, 0, len(r.perfiles))
	for _, perfil := range r.perfiles {
		lista = append(lista, perfil)
	}
	return lista
}
