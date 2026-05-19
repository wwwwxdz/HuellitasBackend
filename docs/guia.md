# Guía de Despliegue y Arquitectura del Sistema

## 1. Infraestructura y Despliegue
- **Backend (API en Go):** Desplegado en **Dokploy**.
- **Base de Datos (PostgreSQL):** Alojada en **Supabase** (administrada a través de Dokploy).
- **Panel Administrativo:** Desplegado en **Netlify**.

---

## 2. Autenticación, Sesión y Presencia en Tiempo Real

El sistema utiliza un mecanismo híbrido para controlar la sesión, la autenticación y el estado de conexión ("online/offline") de los usuarios.

### A. Inicio de Sesión (Login)
- **Endpoint:** `POST /api/v1/auth/login`
- **Funcionamiento:**
  1. El cliente envía su correo y contraseña.
  2. El backend busca el usuario por email y valida la contraseña encriptada mediante `bcrypt`.
  3. Si las credenciales son válidas, se genera un token JWT firmado con el secreto configurado en las variables de entorno (`JWT_SECRET`).
  4. Se actualiza la columna `ultimo_login` en la base de datos y se registra un ping inicial (`UpdateUltimoPing`), colocando al usuario en estado **online** inmediatamente.
  5. Se devuelve un DTO con el Token y la información del usuario (`UsuarioPublicoDTO`).

> [!NOTE]
> Se permite el inicio de sesión a usuarios baneados únicamente para que puedan obtener un token con el cual apelar a través de las API permitidas. El bloqueo de otras acciones se realiza a través de middlewares específicos.

### B. Cierre de Sesión (Logout)
- **Endpoint:** `POST /api/v1/auth/logout` (Protegido con JWT)
- **Funcionamiento:**
  1. Se recupera el ID del usuario del contexto del JWT.
  2. Se invoca a `ClearUltimoPing` en la base de datos, lo que establece la columna `ultimo_ping` en `NULL`.
  3. Esto cambia de inmediato el estado del usuario a **offline**.

---

## 3. Control de Estado Activo y Ciclo de Heartbeat (¿WS o HTTP?)

Para determinar si un usuario está **Activo (Online)**, el backend evalúa lo siguiente en el mapper de usuarios:
```go
Activo: u.Activo || (u.UltimoPing != nil && time.Now().UTC().Sub(u.UltimoPing.UTC()) < 90*time.Second)
```
Es decir, un usuario está online si su bandera `Activo` es explícita o si registró su último ping hace **menos de 90 segundos**.

### ¿Usamos WebSockets (`ws`)?
**Sí.** El sistema integra un Hub de WebSockets global (`NotificationHub`) para notificaciones en tiempo real, chat y control de presencia en la ruta:
`GET /api/v1/notificaciones/ws`

### ¿Seguimos usando el Heartbeat HTTP (`/auth/heartbeat`)?
El endpoint HTTP `POST /api/v1/auth/heartbeat` **sigue existiendo y es funcional**, pero **su uso periódico mediante HTTP ya no es necesario** en los clientes que mantienen abierta una conexión de WebSocket.

El Hub de WebSockets realiza esta tarea de forma implícita y automatizada:

1. **Al Conectarse (`Register`):** 
   Cuando la app móvil o web abre la conexión WebSocket, el backend la registra en el `NotificationHub` y ejecuta un ping automático en la base de datos (`UpdateUltimoPing`), marcando al usuario como **online**.
   
2. **Ciclo Ping-Pong Nativo en WebSocket (Heartbeat Automático):**
   - El servidor ejecuta un bucle de escritura (`WritePump`) que envía de forma activa un mensaje `websocket.PingMessage` nativo al cliente cada **30 segundos**.
   - El cliente responde automáticamente con un `PongMessage`.
   - Al recibir este Pong, el backend ejecuta el `SetPongHandler` en el lector (`ReadPump`), actualizando automáticamente la fecha de `ultimo_ping` en la base de datos:
     ```go
     c.Conn.SetPongHandler(func(string) error {
         _ = c.Conn.SetReadDeadline(time.Now().Add(5 * time.Minute))
         if hub.repo != nil {
             _ = hub.repo.UpdateUltimoPing(context.Background(), c.IDUsuario)
         }
         return nil
     })
     ```
   - Adicionalmente, cualquier mensaje entrante que envíe el cliente en el canal de WebSocket actualiza de igual manera el ping.

3. **Al Desconectarse (`Unregister`):**
   Cuando el cliente pierde la conexión o cierra la aplicación (última pestaña/instancia activa):
   - Se elimina de la lista de conexiones activas del Hub.
   - Si no quedan conexiones abiertas para ese usuario, se invoca a `ClearUltimoPing`, marcándolo automáticamente como **offline** sin necesidad de esperar a que expire el timeout de 90 segundos.

### Resumen del Flujo de Presencia
- **Conexión WebSocket establecida:** Usuario pasa a **Online** inmediatamente.
- **Conexión activa:** Se mantiene **Online** de forma eficiente sin llamadas HTTP adicionales mediante el ciclo Ping-Pong interno (cada 30s) del WebSocket.
- **Conexión cerrada:** Usuario pasa a **Offline** inmediatamente (si fue su última pestaña o app activa).
- **HTTP Heartbeat (`/auth/heartbeat`):** Reservado únicamente como fallback para clientes o vistas que no utilicen la conexión WebSocket en tiempo real.