# Estructura de archivos (Hexagonal)
<details>
<summary>Estructura</summary>

```yaml
myapp/
├─ cmd/
│  └─ api/
│     └─ main.go
│
├─ internal/
│  ├─ app/
│  │  ├─ factory/
│  │  │  └─ factory.go
│  │  └─ bootstrap/
│  │     └─ wire.go
│  │
│  ├─ config/
│  │  ├─ config.go
│  │  └─ env.go
│  │
│  ├─ domain/
│  │  ├─ user/
│  │  │  ├─ entity.go
│  │  │  ├─ value_objects.go
│  │  │  ├─ repository.go
│  │  │  └─ errors.go
│  │  └─ account/
│  │     ├─ entity.go
│  │     ├─ repository.go
│  │     └─ errors.go
│  │
│  ├─ application/
│  │  ├─ ports/
│  │  │  ├─ in/
│  │  │  │  └─ user_usecases.go
│  │  │  └─ out/
│  │  │     ├─ user_repository.go
│  │  │     ├─ account_repository.go
│  │  │     ├─ clock.go
│  │  │     └─ tx.go
│  │  │
│  │  ├─ user/
│  │  │  ├─ dto.go
│  │  │  ├─ create.go
│  │  │  ├─ get_by_id.go
│  │  │  ├─ update.go
│  │  │  ├─ delete.go
│  │  │  └─ stats_under_30.go
│  │  │
│  │  └─ common/
│  │     ├─ errors.go
│  │     └─ validation.go
│  │
│  ├─ adapters/
│  │  ├─ in/
│  │  │  └─ http/
│  │  │     ├─ server/
│  │  │     │  ├─ server.go
│  │  │     │  └─ routes.go
│  │  │     ├─ handlers/
│  │  │     │  ├─ user_handler.go
│  │  │     │  └─ account_handler.go
│  │  │     ├─ middleware/
│  │  │     │  ├─ request_id.go
│  │  │     │  ├─ logging.go
│  │  │     │  └─ recover.go
│  │  │     └─ presenters/
│  │  │        ├─ http_errors.go
│  │  │        └─ responses.go
│  │  │
│  │  └─ out/
│  │     ├─ persistence/
│  │     │  └─ mysql/
│  │     │     ├─ db.go
│  │     │     ├─ migrations/
│  │     │     │  ├─ 001_create_users.sql
│  │     │     │  └─ 002_create_accounts.sql
│  │     │     ├─ user_repository_mysql.go
│  │     │     └─ account_repository_mysql.go
│  │     │
│  │     ├─ messaging/
│  │     │  ├─ kafka/
│  │     │  │  ├─ producer.go
│  │     │  │  └─ consumer.go
│  │     │  └─ rabbitmq/
│  │     │     ├─ publisher.go
│  │     │     └─ subscriber.go
│  │     │
│  │     └─ cache/
│  │        └─ redis/
│  │           ├─ client.go
│  │           └─ user_cache.go
│  │
│  ├─ observability/
│  │  ├─ logger/
│  │  │  ├─ logger.go
│  │  │  └─ zap.go
│  │  └─ metrics/
│  │     └─ metrics.go
│  │
│  ├─ platform/
│  │  ├─ time/
│  │  │  ├─ clock.go
│  │  │  └─ system_clock.go
│  │  └─ db/
│  │     └─ tx.go
│  │
│  └─ shared/
│     ├─ utils/
│     │  ├─ strings/
│     │  │  └─ sanitize.go
│     │  ├─ slices/
│     │  │  └─ empty.go
│     │  └─ json/
│     │     └─ parse.go
│     └─ constants/
│        └─ constants.go
│
├─ api/
│  └─ openapi.yaml
│
├─ scripts/
│  ├─ migrate.sh
│  └─ seed.sh
│
├─ deployments/
│  ├─ docker/
│  │  ├─ Dockerfile
│  │  └─ docker-compose.yml
│  └─ k8s/
│     └─ (manifests en el futuro)
│
├─ .env.example
├─ Makefile
├─ go.mod
└─ README.md
```
</details>


## Como mapea a Hexagonal
**internal/domain/***: entidades, value objects, reglas puras, interfaces de repositorio “del dominio”.

**internal/application/***: casos de uso (create/get/update/delete/stats), DTOs, validaciones de entrada, puertos.

**internal/adapters/in/http**: handlers, routing, middleware, presenters (HTTP ↔ aplicación).

**internal/adapters/out/persistence/mysql**: implementación del repo contra MySQL + migrations.

**internal/app/factory**: composición (DI): crea logger, DB, repos, usecases, server.

**internal/shared/utils**: utilitarios (sanitize, slices empty, json parse), sin acoplar al dominio.

## Detalles
### cmd/
#### cmd/api/main.go
Es la entrada del programa.
Casi no tiene lógica: llama a la factory, levanta el server y maneja el shutdown.
No conoce detalles de DB, repos, etc.

### internal/app/ (composición / arranque)
#### internal/app/factory/factory.go
Arma el grafo de dependencias (Dependency Injection).
Crea: config, logger, conexión DB, repos, usecases, HTTP server, etc.
Devuelve un “App” listo para correr (o directamente corre el server). Esto podria ser ejecutado incluso para un start de una lambda en aws

#### internal/app/bootstrap/wire.go 
Lugar para separar “pegamento” de arranque:
inicialización ordenada (logger -> config -> db -> migraciones -> repos -> usecases -> server) lifecycle (start/stop)
Si después querés usar wire (google/wire) o algo similar, este archivo queda como “enganche”.
factory.go: “Construyo el objeto App” (o el Server) con todas sus dependencias.

wire.go (bootstrap): “Decido en qué orden inicializo cosas, qué se inicia primero, qué se apaga último, y cómo manejo lifecycle (start/stop), migraciones, healthchecks, etc.”

Si lo mantenés simple, podés borrar bootstrap/ y que factory haga todo.
Si el arranque crece (migraciones, warmups, scheduler, consumers, health, graceful shutdown), bootstrap te evita que factory.go sea un monstruo.


### internal/config/ (variables de entorno + config)
#### internal/config/config.go
Define el struct Config (por ej: DB host, port, user, pass, log level, server port).
Es el “contrato” de config que usa el resto. Tiene todos los detalles de la config.

#### internal/config/env.go
Carga config desde variables de entorno (y si querés, desde .env en local).
Valida: campos obligatorios, defaults, parseo de ints/bools. En otras palabras lee el archivo de config.

### internal/domain/ (núcleo del negocio, puro)
Regla clave: domain no depende de nada externo (ni HTTP, ni SQL, ni libs de framework).

#### internal/domain/user/entity.go
Define la entidad User: campos, invariantes, métodos de negocio básicos.
Ej: MarkDeleted(), UpdateProfile(...), etc.

#### internal/domain/user/value_objects.go
Tipos con reglas: Email, UserID, Gender, etc.
Encapsulan validación/normalización (ej: email lowercase).

#### internal/domain/user/repository.go
Interfaz del repositorio desde la mirada del dominio.
Ej: Save(User), FindByID(id), SoftDelete(id)… (solo “qué necesita el dominio”).

#### internal/domain/user/errors.go
Errores del dominio: ErrInvalidEmail, ErrUserNotFound (o tipos de error).
Útil para no mezclar errores de MySQL con lógica.

### internal/domain/account/ (segunda entidad)
#### entity.go
Entidad Account (por ejemplo: AccountID, UserID, balance, status, etc.)

#### repository.go
Contrato AccountRepository.

#### errors.go
Errores propios de cuenta.

### internal/application/ (casos de uso)
Aquí vive la lógica de aplicación: orquestar dominio + puertos + validaciones de entrada.
No debería saber nada de HTTP ni de SQL.

#### internal/application/ports/in/user_usecases.go
Interfaces que exponen la aplicación “hacia afuera”.
Ej: CreateUser, GetUserByID, UpdateUser, DeleteUser, StatsUnder30.
Los handlers HTTP dependen de estas interfaces (no del concreto).

#### internal/application/ports/out/user_repository.go
Interfaces que la aplicación necesita “hacia afuera” para persistir.
Normalmente “repo” + cosas como cache, publisher de eventos.

#### internal/application/ports/out/account_repository.go
Igual pero para cuentas.
internal/application/ports/out/clock.go
Interfaz Clock para obtener “now”.
Sirve para testear created_at, updated_at, etc. sin depender del tiempo real.

#### internal/application/ports/out/tx.go
Interfaz de transacciones (Begin/Commit/Rollback) o UnitOfWork.
Para casos donde un usecase toca varias tablas (User + Account).
Sirve cuando un caso de uso necesita hacer varias operaciones atómicas.

Ejemplo clásico:
Crear User
Crear Account asociada
Si falla la segunda, no querés que quede el user creado “a medias”.

En MVC tradicional lo resolvés pasando db.Begin() por todos lados.
En hexagonal, intentás que la aplicación no dependa del driver SQL, entonces definís un puerto (interfaz) de transacciones.
---

#### internal/application/user/dto.go
DTOs de entrada/salida del caso de uso (no HTTP).
Ej: CreateUserInput, UserOutput, UpdateUserInput.
No deberían tener tags de JSON del handler (eso es del adapter).

#### internal/application/user/create.go
Caso de uso: validar input, construir entidad User, guardar en repo, devolver output.

#### internal/application/user/get_by_id.go
Caso de uso: buscar user, manejar not found, mapear a output.

#### internal/application/user/update.go
Caso de uso: traer user, aplicar reglas, persistir.

#### internal/application/user/delete.go
Caso de uso: soft delete (marcar deleted_at o flag).

#### internal/application/user/stats_under_30.go
Caso de uso con lógica tipo: promedio edad < 30, conteo por género, etc.
Ideal para modelar como query: o lo calculás en SQL vía repo, o traés usuarios y calculás.

---
#### internal/application/common/errors.go
Errores “de aplicación” (ej: ErrValidation, ErrUnauthorized si existiera).
Para que adapters los traduzcan bien a HTTP codes.

#### internal/application/common/validation.go
Helpers para validación de inputs (reglas a nivel app, no dominio).
Ej: “nombre no vacío” o “edad en rango” si no es value object.
---

### internal/adapters/ (mundo externo)
#### internal/adapters/in/http/server/server.go
Construye el servidor HTTP (router, middlewares, start/stop).
No contiene lógica de negocio, solo plumbing.

#### internal/adapters/in/http/server/routes.go
Define rutas y conecta handler a cada endpoint.
Ej: POST /users -> UserHandler.Create.
---
#### internal/adapters/in/http/handlers/user_handler.go
Recibe requests HTTP, parsea JSON, valida lo mínimo (shape), llama usecase.
Traduce errores a HTTP a través de presenters.

#### internal/adapters/in/http/handlers/account_handler.go
Igual pero para endpoints de cuentas.
---

#### internal/adapters/in/http/middleware/request_id.go
Genera o propaga un Request ID para trazabilidad.

#### internal/adapters/in/http/middleware/logging.go
Logging de requests (method, path, status, latency).

#### internal/adapters/in/http/middleware/recover.go
Recupera panics y devuelve 500 controlado (y loggea).
---

#### internal/adapters/in/http/presenters/http_errors.go
Traduce errores del dominio/app a status codes y body estándar.
Ej: ErrUserNotFound -> 404.

#### internal/adapters/in/http/presenters/responses.go
Formato de respuesta consistente: {"data":..., "error":...} etc.
“Cómo se ve” la API.

### internal/adapters/out/persistence/mysql/ (MySQL)
#### db.go
Crea pool/conexión a MySQL, opciones, ping, cierre.

#### migrations/001_create_users.sql
SQL para tabla users.
Incluye campos para soft delete (deleted_at o is_deleted).

#### migrations/002_create_accounts.sql
SQL tabla accounts, FK user_id.

#### user_repository_mysql.go
Implementación concreta de UserRepository.
Hace queries SQL, mapea filas <-> entidad/dto del dominio.

#### account_repository_mysql.go
Igual para Account.

### internal/adapters/out/messaging/ (futuro)
#### kafka/producer.go y kafka/consumer.go
Publicar/consumir eventos (ej: UserCreated).

#### rabbitmq/publisher.go y rabbitmq/subscriber.go
Alternativa similar con Rabbit.
Esto no se usa al principio, pero la carpeta ya te deja el “slot”.

### internal/adapters/out/cache/redis/
#### client.go
Crea cliente redis y lo cierra.

#### user_cache.go
Implementación de caché (get/set) para user, si después querés.


## Notas
- No agrego la parte de Platform **platform/** es opcional y a veces confunde.

Se usa cuando querés agrupar “implementaciones técnicas genéricas” que, no son dominio
no son adapters de un protocolo específico (HTTP, MySQL), son cosas cross-cutting reutilizables

¿Por qué meter Clock ahí?
Hay dos estilos válidos:

Estilo A (más hexagonal): Clock es un port/out de la aplicación
Interface en application/ports/out/clock.go
Implementación en adapter platform/time/system_clock.go o directamente en adapters/out/time/...

Estilo B (más pragmático): Clock está en platform/time como “infra utilitaria”
La app lo usa para testear tiempo sin depender de time.Now().

El estilo A es más claro.

¿Y db/tx.go?

Misma idea: “infra genérica para manejar transacciones” (implementación).
Pero ojo: la interface del tx manager debería estar en ports/out, y la implementación en el adapter MySQL.

Entonces una versión más clara sería:

internal/application/ports/out/tx.go (interface TxManager)
internal/adapters/out/persistence/mysql/tx_manager.go (implementación con database/sql)

- Tampoco agrege la carpeta observability