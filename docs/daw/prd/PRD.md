# PRD-002: GymApp — Sistema de Gestión de Gimnasio (v2)

## Contexto y Problema

En un gimnasio pequeño o mediano, la gestión diaria se resuelve con cuadernos, Excel
o apps genéricas que no se ajustan al flujo real. El acceso se controla con un código
que el socio anota en una hoja, los pagos se registran cuando hay tiempo, y el
entrenador planifica rutinas de memoria. No hay una vista centralizada de cuántos
socios están activos, quién adeuda, ni cuánta facturación entra por mes.

GymApp nace para resolver esto: un sistema que combina control de acceso
(validando que el socio esté al día con su cuota), un dashboard financiero en
tiempo real y gestión de rutinas y ejercicios para cada socio.

**Nota sobre roles:** Este PRD asume dos roles — Administrador y Socio — con
permisos diferenciados. La autenticación (login/registro/RBAC) está fuera de
alcance de esta versión, pero los RF definen qué puede hacer cada rol para que
la implementación futura de auth respete estos límites.

Personas:
- Administrador: quiere ver de un vistazo la salud del gym — cuántos socios
  pagan, cuánto facturó este mes, quién es moroso y cuánta gente entra y sale.
  Necesita tomar decisiones rápido sin armar planillas.
- Socio/Cliente del gym: quiere entrar al gym sin demoras, saber que su acceso
  está habilitado, ver su historial de pagos y sus rutinas asignadas.

## Objetivos

Que el administrador del gym tenga una vista centralizada y en tiempo real de
acceso, pagos y finanzas, y que el socio pueda hacer check-in de forma instantánea
validando su estado de pago. Reducir a cero el control manual de acceso y dar al
administrador métricas financieras útiles sin planillas.

## Requerimientos Funcionales

### Acceso (Check-in / Check-out)

- RF-01: El sistema debe permitir a un socio hacer check-in presentando su
  código de acceso. El sistema valida que: el código exista, el socio no sea
  moroso, tenga un pago vigente (fecha_vencimiento >= fecha actual) y no tenga
  un check-in abierto. Si todas las validaciones pasan, registra la entrada
  con timestamp.
- RF-02: El sistema debe permitir a un socio hacer check-out, registrando la
  hora de salida. Solo puede haber un check-in abierto por socio a la vez.

### Dashboard y Finanzas

- RF-03: El sistema debe mostrar al administrador un dashboard financiero con:
  ingreso mensual total, desglose por método de pago (efectivo, tarjeta,
  transferencia), cantidad total de socios, socios por estado (activo, inactivo,
  moroso) y cantidad de accesos del día.
- RF-04: El sistema debe mostrar al administrador un log de accesos en tiempo
  real con los últimos registros de entrada y salida, actualizado con polling
  automático cada 10 segundos.

### Clientes

- RF-05: El sistema debe permitir al administrador crear un cliente con:
  nombre, email, teléfono. Al crearlo, el sistema asigna automáticamente un
  código de acceso único y estado "activo".
- RF-06: El sistema debe permitir al administrador listar todos los clientes
  con paginación (parámetros page y size, tamaño por defecto 20).
- RF-07: El sistema debe permitir al administrador actualizar los datos de un
  cliente existente (nombre, email, teléfono).
- RF-08: El sistema debe permitir al administrador cambiar el estado de un
  cliente (activo, inactivo, moroso).
- RF-09: El sistema debe permitir al socio ver sus propios datos (nombre,
  email, teléfono, estado, código de acceso).
- RF-10: El sistema debe permitir al socio listar sus propios pagos
  históricos con paginación.

### Planes de Membresía

- RF-11: El sistema debe permitir al administrador crear un plan con: nombre,
  precio y duración en días.
- RF-12: El sistema debe permitir al administrador listar todos los planes.
- RF-13: El sistema debe permitir al administrador actualizar un plan existente
  (nombre, precio, duración en días).
- RF-14: El sistema debe permitir al administrador eliminar un plan.

### Pagos

- RF-15: El sistema debe permitir al administrador registrar un pago asociando
  un cliente y un plan, con: monto, fecha de pago, método de pago (efectivo,
  tarjeta, transferencia) y fecha de vencimiento.
- RF-16: El sistema debe permitir al administrador listar todos los pagos con
  paginación y filtro opcional por cliente.
- RF-17: El sistema debe permitir al administrador eliminar un pago registrado.

### Ejercicios

- RF-18: El sistema debe permitir al administrador crear un ejercicio con:
  nombre, grupo muscular y URL multimedia.
- RF-19: El sistema debe permitir al administrador listar todos los ejercicios.
- RF-20: El sistema debe permitir al administrador actualizar un ejercicio
  existente (nombre, grupo muscular, URL multimedia).
- RF-21: El sistema debe permitir al administrador eliminar un ejercicio.

### Rutinas

- RF-22: El sistema debe permitir al administrador crear una rutina asociada a
  un cliente, con nombre y fecha de creación automática.
- RF-23: El sistema debe permitir al administrador agregar ejercicios a una
  rutina especificando: ejercicio, día de la semana, series, repeticiones, RPE
  sugerido y peso sugerido.
- RF-24: El sistema debe permitir al administrador listar las rutinas de un
  cliente.
- RF-25: El sistema debe permitir al administrador actualizar los ejercicios
  asignados a una rutina (series, repeticiones, RPE, peso, día).
- RF-26: El sistema debe permitir al administrador eliminar una rutina.
- RF-27: El sistema debe permitir al socio ver sus propias rutinas asignadas
  con los ejercicios, series, repeticiones, RPE y peso sugerido por día.

### Infraestructura y UI

- RF-28: El sistema debe exponer una API REST bajo `/api/v1` con los
  siguientes grupos de endpoints: `/accesos` (check-in, check-out, log),
  `/finanzas` (dashboard), `/clientes` (CRUD), `/planes` (CRUD),
  `/pagos` (CRUD), `/ejercicios` (CRUD), `/rutinas` (CRUD + ejercicios).
- RF-29: El frontend debe permitir alternar entre modo oscuro y claro con
  persistencia de preferencia en localStorage.

## Requerimientos No Funcionales

- RNF-01: El check-in debe responder en menos de 2 segundos (percentil 95),
  incluyendo la validación de pago y estado del cliente.
- RNF-02: La base de datos PostgreSQL debe usar UUID como clave primaria en
  las tablas `clientes` y `pagos` para evitar colisiones en escenarios
  multi-instancia.
- RNF-03: El endpoint `/api/v1/accesos/debug` no debe existir en el entorno
  de producción. Debe ser eliminado o deshabilitado al desplegar.
- RNF-04: En producción, el CORS debe estar restringido al dominio del
  frontend desplegado (ejemplo: `https://gymapp.ejemplo.com`). En desarrollo,
  se permite `localhost:3000`.
- RNF-05: El script `init.sql` debe ser idempotente: ejecutarlo múltiples
  veces no debe duplicar datos seed ni producir errores.
- RNF-06: La infraestructura debe ser containerizada con Docker Compose de
  forma que un nuevo entorno de desarrollo esté operativo con un solo comando
  (`docker compose up`).
- RNF-07: La lista de clientes paginada debe devolver la respuesta en menos
  de 1 segundo (percentil 95) con hasta 10,000 registros.
- RNF-08: El dashboard financiero debe calcular las métricas en tiempo de
  consulta (sin caché previa) y responder en menos de 3 segundos
  (percentil 95).

## Criterios de Aceptación

### Acceso

- AC-01 (RF-01): Dado un socio con pago vigente (fecha_vencimiento = 2026-08-15)
  y estado "activo", cuando ingresa su código de acceso, entonces el sistema
  registra la entrada y devuelve HTTP 200 con el timestamp de entrada.
- AC-02 (RF-01): Dado un socio con estado "moroso", cuando intenta hacer
  check-in, entonces el sistema rechaza con HTTP 403 y no registra entrada.
- AC-03 (RF-01): Dado un socio con pago vencido (fecha_vencimiento = 2026-06-01,
  fecha actual = 2026-07-30), cuando intenta hacer check-in, entonces el
  sistema rechaza con HTTP 403 y no registra entrada.
- AC-04 (RF-01): Dado un socio con un check-in abierto (sin check-out previo),
  cuando intenta hacer check-in nuevamente, entonces el sistema rechaza con
  HTTP 409 y no registra una segunda entrada.
- AC-05 (RF-01): Dado un código de acceso inexistente, cuando se intenta
  check-in, entonces el sistema responde HTTP 404.
- AC-06 (RF-02): Dado un socio con check-in abierto, cuando hace check-out,
  entonces el sistema registra la hora de salida y devuelve HTTP 200.
- AC-07 (RF-02): Dado un socio sin check-in abierto, cuando intenta hacer
  check-out, entonces el sistema responde HTTP 400 indicando que no hay
  sesión abierta.

### Dashboard y Finanzas

- AC-08 (RF-03): Dado el dashboard financiero, cuando se consulta, entonces
  devuelve: ingreso mensual total (suma de montos de pagos del mes actual),
  desglose por método de pago (efectivo, tarjeta, transferencia), total de
  socios, socios por estado (activo, inactivo, moroso) y accesos del día.
- AC-09 (RF-04): Dado el log de accesos, cuando se consulta, entonces devuelve
  los últimos 50 registros de entrada/salida ordenados por fecha descendente,
  con polling cada 10 segundos.

### Clientes

- AC-10 (RF-05): Dados los datos {nombre: "Juan Pérez", email: "juan@mail.com",
  telefono: "1234567890"}, cuando el administrador crea el cliente, entonces el
  sistema responde HTTP 201 con el cliente creado, un `codigo_acceso` único de
  6 caracteres y estado "activo".
- AC-11 (RF-06): Dados 45 clientes en la base, cuando el administrador lista
  clientes con page=1 y size=20, entonces el sistema devuelve 20 clientes y
  un total de 45.
- AC-12 (RF-07): Dado un cliente existente con id "abc-123", cuando el
  administrador actualiza su email a "nuevo@mail.com", entonces el sistema
  responde HTTP 200 y el email queda actualizado.
- AC-13 (RF-08): Dado un cliente con estado "activo", cuando el administrador
  cambia su estado a "moroso", entonces el sistema responde HTTP 200 y el
  estado queda actualizado.
- AC-14 (RF-09): Dado el socio con id "socio-1", cuando consulta sus datos,
  entonces el sistema devuelve solo los datos de ese socio (nombre, email,
  teléfono, estado, código de acceso) y no los de otros socios.
- AC-15 (RF-10): Dado el socio con id "socio-1" con 3 pagos registrados,
  cuando consulta su historial de pagos, entonces el sistema devuelve los 3
  pagos de ese socio y no los de otros socios.

### Planes de Membresía

- AC-16 (RF-11): Dados los datos {nombre: "Mensual", precio: 15000,
  duracion_dias: 30}, cuando el administrador crea el plan, entonces el
  sistema responde HTTP 201 con el plan creado.
- AC-17 (RF-12): Dados 3 planes en la base, cuando el administrador lista
  planes, entonces el sistema devuelve los 3 planes.
- AC-18 (RF-13): Dado un plan existente con id 1, cuando el administrador
  actualiza su precio a 18000, entonces el sistema responde HTTP 200 y el
  precio queda actualizado.
- AC-19 (RF-14): Dado un plan existente con id 1, cuando el administrador lo
  elimina, entonces el sistema responde HTTP 200 y el plan ya no aparece en
  la lista.

### Pagos

- AC-20 (RF-15): Dados los datos {cliente_id: "abc-123", plan_id: 1,
  monto: 15000, metodo_pago: "efectivo", fecha_vencimiento: "2026-08-30"},
  cuando el administrador registra el pago, entonces el sistema responde
  HTTP 201 con el pago creado.
- AC-21 (RF-16): Dados 10 pagos en la base, cuando el administrador lista
  pagos con page=1 y size=20, entonces el sistema devuelve los 10 pagos.
- AC-22 (RF-16): Dados 5 pagos del cliente "abc-123" y 3 del cliente
  "def-456", cuando el administrador lista pagos filtrando por cliente
  "abc-123", entonces devuelve solo los 5 pagos de ese cliente.
- AC-23 (RF-17): Dado un pago existente con id 1, cuando el administrador lo
  elimina, entonces el sistema responde HTTP 200 y el pago ya no aparece en
  la lista.

### Ejercicios

- AC-24 (RF-18): Dados los datos {nombre: "Sentadilla", grupo_muscular:
  "piernas", url_multimedia: "https://ejemplo.com/sentadilla.mp4"}, cuando el
  administrador crea el ejercicio, entonces el sistema responde HTTP 201 con
  el ejercicio creado.
- AC-25 (RF-19): Dados 10 ejercicios, cuando el administrador lista
  ejercicios, entonces el sistema devuelve los 10 ejercicios.
- AC-26 (RF-20): Dado un ejercicio existente con id 1, cuando el administrador
  actualiza su grupo muscular a "cuádriceps", entonces el sistema responde
  HTTP 200 y el grupo muscular queda actualizado.
- AC-27 (RF-21): Dado un ejercicio existente con id 1, cuando el administrador
  lo elimina, entonces el sistema responde HTTP 200 y el ejercicio ya no
  aparece en la lista.

### Rutinas

- AC-28 (RF-22): Dados los datos {cliente_id: "abc-123", nombre_rutina:
  "Rutina Fuerza"}, cuando el administrador crea la rutina, entonces el
  sistema responde HTTP 201 con la rutina creada y fecha de creación automática.
- AC-29 (RF-23): Dada la rutina con id 1, cuando el administrador agrega el
  ejercicio "Sentadilla" al lunes con {series: 4, repeticiones: 8, rpe: 7,
  peso: 60}, entonces el sistema responde HTTP 201 y el ejercicio queda
  asignado a la rutina con esos datos.
- AC-30 (RF-24): Dado el cliente "abc-123" con 2 rutinas, cuando el
  administrador lista las rutinas de ese cliente, entonces el sistema
  devuelve las 2 rutinas con sus ejercicios.
- AC-31 (RF-25): Dado el ejercicio asignado a la rutina 1 el lunes, cuando el
  administrador cambia el día a "martes" y las repeticiones a 10, entonces el
  sistema responde HTTP 200 y los datos quedan actualizados.
- AC-32 (RF-26): Dada la rutina con id 1, cuando el administrador la elimina,
  entonces el sistema responde HTTP 200 y la rutina ya no aparece en la lista
  del cliente.
- AC-33 (RF-27): Dado el socio con rutina asignada, cuando consulta sus
  rutinas, entonces el sistema devuelve las rutinas de ese socio con los
  ejercicios, series, repeticiones, RPE y peso sugerido organizados por día.

### Control de Acceso

- AC-34 (RF-09): Dado el socio A con datos {nombre: "Juan"} y el socio B con
  datos {nombre: "Pedro"}, cuando el socio A consulta sus datos, entonces el
  sistema devuelve solo los datos de Juan y no los de Pedro.
- AC-35 (RF-10): Dado el socio A con 2 pagos y el socio B con 5 pagos, cuando
  el socio A consulta su historial de pagos, entonces devuelve solo sus 2
  pagos y no los de B.
- AC-36 (RF-27): Dado el socio A con 1 rutina y el socio B con 3 rutinas,
  cuando el socio A consulta sus rutinas, entonces devuelve solo su 1 rutina
  y no las de B.

### Infraestructura

- AC-37 (RNF-05): Dado el script init.sql, cuando se ejecuta 3 veces
  consecutivas, entonces la base de datos queda con exactamente los mismos
  registros seed que al ejecutarlo una vez.
- AC-38 (RNF-06): Dado un entorno limpio con Docker Compose instalado, cuando
  se ejecuta `docker compose up`, entonces el backend, frontend y base de
  datos están operativos en menos de 2 minutos.

## Fuera de Alcance

Autenticación y autorización (login/registro/RBAC) · notificaciones push o
email · app móvil nativa · integración con MercadoPago u otras pasarelas de
pago · reportes PDF/exportables · multi-gimnasio · gestión de horarios de
atención · control de aforo máximo · multi-idioma · backup automático de
base de datos.

## Riesgos y Dependencias

- Riesgo: no hay autenticación — cualquier persona puede acceder al dashboard
  financiero y a los datos de clientes. Mitigación: implementar auth
  (JWT/sesiones) antes de producción; los RF definen permisos por rol para
  que la implementación de auth respete los límites.
- Riesgo: el endpoint `/api/v1/accesos/debug` expone todos los registros
  sin restricción. Mitigación: RNF-03 exige su eliminación en producción.
- Riesgo: CORS está configurado a `AllowOrigins: "*"`. Mitigación: RNF-04
  exige restringir al dominio del frontend en producción.
- Riesgo: las tablas `rutinas`, `ejercicios` y `rutina_ejercicios` existen
  en el schema pero no tienen endpoints. Mitigación: RF-18 a RF-27 definen
  los endpoints necesarios.
- Riesgo: RF-05 a RF-27 requieren CRUDs que no existen actualmente.
  Mitigación: priorizar implementación en orden: clientes → pagos → planes
  → ejercicios → rutinas.
- Dependencia: Docker y Docker Compose para la base de datos.
- Dependencia: Go 1.21+ y Node.js 18+ para desarrollo local.
- Dependencia: PostgreSQL 16 (Alpine) como motor de base de datos.
