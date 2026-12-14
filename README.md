
Blanca Segovia
Asignatura / Carrera: PROGRAMACION ORIENTADA A OBJETOS /ING. EN CIBERSEGURIDAD 
Fecha: 13 de diciembre de 2026
Objetivo del Programa

Diseñar e implementar un servicio backend modular en Go que aplique los principios fundamentales de la Programación Orientada a Objetos (encapsulamiento, composición, abstracción mediante interfaces y polimorfismo), combinados con concurrencia nativa de Go, para simular el funcionamiento real de una plataforma de streaming: administración de películas y series, gestión de favoritos y progreso por perfil de usuario, y registro asíncrono de eventos de reproducción.
 Arquitectura y Principales Funcionalidades del Código

El proyecto está organizado en paquetes independientes con responsabilidades bien definidas:
ESTRUCTURA.
streaming_oop/
├── go.mod
├── main.go
├── domain/
│   └── media.go
├── catalog/
│   └── repository.go
├── streaming/
│   └── engine.go
└── api/
    └── server.go

domain/ (media.go) — Modelo de Dominio y Polimorfismo
Interfaz Reproducible: Define el contrato polimórfico (GetID(), GetTitulo(), TipoContenido(), Reproducir(calidad)), permitiendo tratar películas y series de manera uniforme.
Composición y Encapsulamiento: Las estructuras Pelicula y Serie componen una base común (MediaBase) con atributos privados y métodos getters controlados, además de propiedades específicas (director para películas; temporadas y episodios para series).
Validaciones de Negocio: Los constructores (NuevaPelicula, NuevaSerie) garantizan la integridad de los datos antes de instanciar cada entidad.

2. catalog/ (repository.go) — Repositorio Thread-Safe y Perfiles
Almacenamiento Concurrente Seguro: RepositorioCatalogo utiliza sync.RWMutex para proteger el acceso concurrente en memoria a los mapas de contenidos y perfiles de usuario.
Generación de Identificadores Únicos: Integración con el módulo externo github.com/google/uuid para asignar IDs únicos a cada título y usuario.
Funciones de Primera Clase (FiltroMedia): Permite realizar búsquedas dinámicas combinando múltiples criterios (tipo de contenido y género).
Gestión de PerfilUsuario: Encapsula la lista de contenidos favoritos (AlternarFavorito) y el minuto exacto de visualización por cada título (GuardarProgreso).

3. streaming/ (engine.go) — Motor de Eventos Concurrente
Procesamiento Asíncrono: MotorStreaming emplea un channel con búfer y una goroutine en segundo plano para recibir, procesar y almacenar eventos (PLAY, PROGRESS) sin bloquear las peticiones HTTP del cliente.

4. api/ (server.go) — Capa de Exposición HTTP REST
Enrutamiento Moderno (http.ServeMux): Expone endpoints REST estructurados con respuestas estandarizadas en formato JSON (ok, data, error):
GET /health: Verifica el estado activo del servicio.
GET /media y GET /media/{id}: Lista el catálogo completo, filtra por ?tipo= o ?genero=, y consulta detalles por ID.
POST /media: Registra nuevas películas o series en el catálogo.
POST /stream/{id}/play: Inicia la reproducción polimórfica según la calidad solicitada (SD, HD, 4K) y emite un evento al motor concurrente.
POST /users y GET /users: Crea y consulta perfiles de usuario.
POST /users/{id}/favorites/{mediaId}: Marca o desmarca un título como favorito.
POST /users/{id}/progress y GET /users/{id}/progress: Guarda y consulta el progreso de reproducción en minutos.
GET /events: Consulta el historial de eventos registrados por el motor de streaming.

5. main.go — Punto de Entrada y Ciclo de Vida
Inicializa el repositorio con un catálogo base precargado, arranca el motor de streaming, configura el servidor HTTP en http://localhost:8080 con timeouts de seguridad y gestiona el cierre ordenado (graceful shutdown).

 Instrucciones de Ejecución
Clonar o abrir la carpeta del proyecto en la terminal:
cd streaming.evaluacion
Descargar las dependencias del módulo:
go mod tidy
Ejecutar el servidor:
go run .
El servicio quedará disponible en: http://localhost:8080
