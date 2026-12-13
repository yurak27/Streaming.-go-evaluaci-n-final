package streaming

import (
	"fmt"
	"sync"
	"time"
)

// EventoReproduccion representa un evento asíncrono emitido al reproducir o guardar progreso.
type EventoReproduccion struct {
	Timestamp string
	UserID    string
	MediaID   string
	Tipo      string
	Detalle   string
}

// MotorStreaming gestiona telemetría asíncrona mediante Goroutines y Channels.
type MotorStreaming struct {
	eventosCh chan EventoReproduccion
	historial []EventoReproduccion
	mu        sync.RWMutex
	wg        sync.WaitGroup
	cerrado   bool
}

func NuevoMotorStreaming(bufferSize int) *MotorStreaming {
	if bufferSize <= 0 {
		bufferSize = 32
	}
	m := &MotorStreaming{
		eventosCh: make(chan EventoReproduccion, bufferSize),
		historial: make([]EventoReproduccion, 0),
	}

	// GOROUTINE consumidora con FUNCIÓN ANÓNIMA para procesar eventos del canal.
	m.wg.Add(1)
	go func() {
		defer m.wg.Done()
		for ev := range m.eventosCh {
			m.mu.Lock()
			m.historial = append(m.historial, ev)
			m.mu.Unlock()
		}
	}()

	return m
}

// PublicarEvento envía el evento al channel sin bloquear indefinidamente usando select.
func (m *MotorStreaming) PublicarEvento(userID, mediaID, tipo, detalle string) error {
	m.mu.RLock()
	cerrado := m.cerrado
	m.mu.RUnlock()

	if cerrado {
		return fmt.Errorf("el motor de streaming está cerrado")
	}

	ev := EventoReproduccion{
		Timestamp: time.Now().UTC().Format(time.RFC3339),
		UserID:    userID,
		MediaID:   mediaID,
		Tipo:      tipo,
		Detalle:   detalle,
	}

	select {
	case m.eventosCh <- ev:
		return nil
	case <-time.After(500 * time.Millisecond):
		return fmt.Errorf("tiempo de espera agotado al publicar evento en el canal")
	}
}

func (m *MotorStreaming) ObtenerEventos() []EventoReproduccion {
	m.mu.RLock()
	defer m.mu.RUnlock()

	copia := make([]EventoReproduccion, len(m.historial))
	copy(copia, m.historial)
	return copia
}

func (m *MotorStreaming) Cerrar() {
	m.mu.Lock()
	if !m.cerrado {
		m.cerrado = true
		close(m.eventosCh)
	}
	m.mu.Unlock()
	m.wg.Wait()
}
