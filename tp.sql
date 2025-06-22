drop database if exists deantueno_fernandez_saibur_zeolla_db2;
create database deantueno_fernandez_saibur_zeolla_db2;


CREATE TABLE cliente (
  id_cliente SERIAL PRIMARY KEY,
  nombre TEXT NOT NULL,
  apellido TEXT NOT NULL,
  dni INT NOT NULL UNIQUE,
  fecha_nacimiento DATE,
  telefono CHAR(12),
  email TEXT
);

CREATE TABLE operadore (
  id_operadore SERIAL PRIMARY KEY,
  nombre TEXT,
  apellido TEXT,
  dni INT NOT NULL UNIQUE,
  fecha_ingreso DATE,
  disponible BOOLEAN
);

CREATE TABLE cola_atencion (
  id_cola_atencion SERIAL PRIMARY KEY,
  id_cliente INT REFERENCES cliente(id_cliente),
  f_inicio_llamado TIMESTAMP,
  id_operadore INT REFERENCES operadore(id_operadore),
  f_inicio_atencion TIMESTAMP,
  f_fin_atencion TIMESTAMP,
  estado CHAR(15)
);

CREATE TABLE tramite (
  id_tramite SERIAL PRIMARY KEY,
  id_cliente INT REFERENCES cliente(id_cliente),
  id_cola_atencion INT REFERENCES cola_atencion(id_cola_atencion),
  tipo_tramite CHAR(10),
  f_inicio_gestion TIMESTAMP,
  descripcion TEXT,
  f_fin_gestion TIMESTAMP,
  respuesta TEXT,
  estado CHAR(15)
);

CREATE TABLE rendimiento_operadore (
  id_operadore INT REFERENCES operadore(id_operadore),
  fecha_atencion DATE,
  duracion_total_atenciones INTERVAL,
  cantidad_total_atenciones INT,
  duracion_promedio_total_atenciones INTERVAL,
  duracion_atenciones_finalizadas INTERVAL,
  cantidad_atenciones_finalizadas INT,
  duracion_promedio_atenciones_finalizadas INTERVAL,
  duracion_atenciones_desistidas INTERVAL,
  cantidad_atenciones_desistidas INT,
  duracion_promedio_atenciones_desistidas INTERVAL,
  PRIMARY KEY (id_operadore, fecha_atencion)
);

CREATE TABLE error (
  id_error SERIAL PRIMARY KEY,
  operacion CHAR(15),
  id_cliente INT,
  id_cola_atencion INT,
  tipo_tramite CHAR(10),
  id_tramite INT,
  estado_cierre_tramite CHAR(15),
  f_error TIMESTAMP,
  motivo VARCHAR(80)
);

CREATE TABLE envio_email (
  id_email SERIAL PRIMARY KEY,
  f_generacion TIMESTAMP,
  email_cliente TEXT,
  asunto TEXT,
  cuerpo TEXT,
  f_envio TIMESTAMP,
  estado CHAR(10)
);
