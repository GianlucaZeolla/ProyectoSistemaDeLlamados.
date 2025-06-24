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

--Claves Pk, Fk

    alter table clientes add constraint cliente_pk primary key (id_cliente);
	alter table operadore  add constraint operadore_pk primary key (id_operadore);
	alter table cola_atencion  add constraint cola_atencion_pk primary key (id_cola_atencion);
	alter table tramite  add constraint tramite_pk primary key (id_tramite);
	alter table rendimiento_operadore  add constraint rendimiento_operadore_pk primary key (id_operadore, fecha_atencion);
	alter table error  add constraint error_pk primary key (id_error);
	alter table envio_email  add constraint envio_email_pk primary key (id_email);
	alter table datos_de_prueba  add constraint datos_de_prueba_pk primary key (id_orden);

	alter table cola_atencion add constraint fk_cola_cliente foreign key (id_cliente) references cliente(id_cliente) on delete cascade;
	alter table cola_atencion add constraint fk_cola_operadore foreign key (id_operadore) references operadore(id_operadore) on delete set null;

	alter table tramite add constraint fk_tramite_cliente foreign key (id_cliente) references cliente(id_cliente) on delete cascade;
	alter table tramite add constraint fk_tramite_cola foreign key (id_cola_atencion) references cola_atencion(id_cola_atencion) on delete cascade;

	alter table rendimiento_operadore add constraint fk_rendimiento_operadore foreign key (id_operadore) references operadore(id_operadore) on delete cascade;

	alter table error add constraint fk_error_cliente foreign key (id_cliente) references cliente(id_cliente) on delete set null;
	alter table error add constraint fk_error_cola foreign key (id_cola_atencion) references cola_atencion(id_cola_atencion) on delete set null;
	alter table error add constraint fk_error_tramite foreign key (id_tramite) references tramite(id_tramite) on delete set null;

	alter table datos_de_prueba add constraint fk_dp_cliente foreign key (id_cliente) references cliente(id_cliente) on delete set null;
	alter table datos_de_prueba add constraint fk_dp_cola foreign key (id_cola_atencion) references cola_atencion(id_cola_atencion) on delete set null;
	alter table datos_de_prueba add constraint fk_dp_tramite foreign key (id_tramite) references tramite(id_tramite) on delete set null;
	

    insert into clientes (id_cliente, nombre, apellido, dni, fecha_nacimiento, telefono, email) values (1, 'ken', 'thompson', 5153057, '1995-05-05', '15-2889-7948', 'ken@thompson.org');
    insert into clientes (id_cliente, nombre, apellido, dni, fecha_nacimiento, telefono, email) values (2, 'dennis', 'ritchie', 25610126, '1955-04-11', '15-7811-5045', 'dennis@ritchie.org');
    insert into clientes (id_cliente, nombre, apellido, dni, fecha_nacimiento, telefono, email) values (3, 'donald', 'knuth', 9168297, '1984-04-05', '15-2780-6005', 'don@knuth.org');
    insert into clientes (id_cliente, nombre, apellido, dni, fecha_nacimiento, telefono, email) values (4, 'rob', 'pike', 4915593, '1946-08-16', '15-1114-9719', 'rob@pike.org');
    insert into clientes (id_cliente, nombre, apellido, dni, fecha_nacimiento, telefono, email) values (5, 'douglas', 'mcilroy', 33187055, '1939-06-09', '15-9625-0245', 'douglas@mcilroy.org');
    insert into clientes (id_cliente, nombre, apellido, dni, fecha_nacimiento, telefono, email) values (6, 'brian', 'kernighan', 13897948, '1992-11-22', '15-6410-6066', 'brian@kernighan.org');
    insert into clientes (id_cliente, nombre, apellido, dni, fecha_nacimiento, telefono, email) values (7, 'bill', 'joy', 34115045, '1954-02-04', '15-4215-8655', 'bill@joy.org');
    insert into clientes (id_cliente, nombre, apellido, dni, fecha_nacimiento, telefono, email) values (8, 'marshall kirk', 'mckusick', 9806005, '1995-12-27', '15-5197-4379', 'marshall_kirk@mckusick.org');
    insert into clientes (id_cliente, nombre, apellido, dni, fecha_nacimiento, telefono, email) values (9, 'theo', 'de raadt', 5149719, '1950-02-07', '15-6470-9444', 'theo@deraadt.org');
    insert into clientes (id_cliente, nombre, apellido, dni, fecha_nacimiento, telefono, email) values (10, 'cristina', 'kirchner', 6250245, '1990-08-17', '15-5291-0113', 'cfk@fpv.gov.ar');
    insert into clientes (id_cliente, nombre, apellido, dni, fecha_nacimiento, telefono, email) values (11, 'diego', 'maradona', 19158655, '1985-02-27', '15-3361-4854', 'diego@dios.com.ar');
    insert into clientes (id_cliente, nombre, apellido, dni, fecha_nacimiento, telefono, email) values (12, 'martín', 'palermo', 5974379, '1918-06-09', '15-9877-3169', 'martin@palermo.com.ar');
    insert into clientes (id_cliente, nombre, apellido, dni, fecha_nacimiento, telefono, email) values (13, 'guillermo', 'barros schelotto', 3910113, '1982-05-03', '15-5020-5695', 'guille@melli.com.ar');
    insert into clientes (id_cliente, nombre, apellido, dni, fecha_nacimiento, telefono, email) values (14, 'susú', 'pecoraro', 7547862, '1935-04-03', '15-6695-9505', 'susu@pecoraro.com.ar');
    insert into clientes (id_cliente, nombre, apellido, dni, fecha_nacimiento, telefono, email) values (15, 'norma', 'aleandro', 26614854, '1992-03-18', '15-9155-4115', 'norma@aleandro.com.ar');
    insert into clientes (id_cliente, nombre, apellido, dni, fecha_nacimiento, telefono, email) values (16, 'soledad', 'silveyra', 7773169, '1957-07-28', '15-9184-4522', 'sole@silveyra.com.ar');
    insert into clientes (id_cliente, nombre, apellido, dni, fecha_nacimiento, telefono, email) values (17, 'libertad', 'lamarque', 32205695, '1971-03-07', '15-6363-9690', 'libertad@lamarque.com.ar');
    insert into clientes (id_cliente, nombre, apellido, dni, fecha_nacimiento, telefono, email) values (18, 'ana maría', 'picchio', 19020903, '1946-08-06', '15-4819-2117', 'ana.maria@picchio.com.ar');
    insert into clientes (id_cliente, nombre, apellido, dni, fecha_nacimiento, telefono, email) values (19, 'niní', 'marshall', 10535508, '1951-09-07', '15-9799-6045', 'nini@marshall.com');
    insert into clientes (id_cliente, nombre, apellido, dni, fecha_nacimiento, telefono, email) values (20, 'claudia', 'lapacó', 30934609, '1961-08-03');
                      ', '15-2005-4879', 'claudia@lapaco.com.ar');

    insert into ordenes (id_orden, operacion, id_cliente) values (1, 'nuevo llamado', 21);
    insert into ordenes (id_orden, operacion, id_cliente) values (2, 'nuevo llamado', 4);
    insert into ordenes (id_orden, operacion) values (3, 'atencion llamado');
    insert into ordenes (id_orden, operacion) values (4, 'atencion llamado');
    insert into ordenes (id_orden, operacion, id_cliente) values (5, 'nuevo llamado', 8);
    insert into ordenes (id_orden, operacion, id_cliente) values (6, 'nuevo llamado', 12);
    insert into ordenes (id_orden, operacion, id_cliente) values (7, 'nuevo llamado', 16);
    insert into ordenes (id_orden, operacion, id_cola_atencion) values (8, 'baja llamado', 2);
    insert into ordenes (id_orden, operacion, id_cola_atencion) values (9, 'baja llamado', 2);
    insert into ordenes (id_orden, operacion, id_cliente) values (10, 'nuevo llamado', 20);
    insert into ordenes (id_orden, operacion, id_cola_atencion, tipo_tramite, descripcion) values (11, 'alta tramite', 1, 'consulta', '¿Es posible suspender temporalmente el servicio por 2 meses? (vacaciones)');
    insert into ordenes (id_orden, operacion, id_cola_atencion, tipo_tramite, descripcion) values (12, 'alta tramite', 1, 'reclamo', 'El monto de la última factura fue debitado dos veces en la tarjeta de crédito');
    insert into ordenes (id_orden, operacion) values (13, 'atencion llamado');
    insert into ordenes (id_orden, operacion) values (14, 'atencion llamado');
    insert into ordenes (id_orden, operacion) values (15, 'atencion llamado');
    insert into ordenes (id_orden, operacion, id_cola_atencion) values (16, 'fin llamado', 1);
    insert into ordenes (id_orden, operacion) values (17, 'atencion llamado');
    insert into ordenes (id_orden, operacion, id_cola_atencion) values (18, 'baja llamado', 3);
    insert into ordenes (id_orden, operacion, id_tramite, estado_cierre_tramite, respuesta_tramite) values (19, 'cierre tramite', 2, 'rechazado', 'Los dos cobros corresponden a facturas de meses diferentes');
    insert into ordenes (id_orden, operacion, id_tramite, estado_cierre_tramite, respuesta_tramite) values (20, 'cierre tramite', 1, 'solucionado', 'Es posible suspender el servicio, avisando con 20 días de anticipación.');
    insert into ordenes (id_orden, operacion, id_cola_atencion) values (21, 'fin llamado', 4);
    insert into ordenes (id_orden, operacion, id_cola_atencion) values (22, 'fin llamado', 5);

    insert into operadore (id_operadore, nombre, apellido, dni, fecha_ingreso, disponible) values (1, 'wilhelm', 'steinitz', 5053058, '2018-05-14', true);
    insert into operadore (id_operadore, nombre, apellido, dni, fecha_ingreso, disponible) values (2, 'emanuel', 'lasker', 24610127, '2018-12-24', true);
    insert into operadore (id_operadore, nombre, apellido, dni, fecha_ingreso, disponible) values (3, 'jose raul', 'capablanca', 9068298, '2019-11-19', true);


--1. ingreso de llamado 
                     
--CREATE OR REPLACE FUNCTION ingresar_llamado(p_id_cliente INT)
--RETURNS INT
--LANGUAGE plpgsql
--AS $$
--DECLARE
--    v_id_cola_atencion INT;
--    v_cliente_existente INT;
--BEGIN
    -- Verificar si el cliente existe
--    SELECT COUNT(*) INTO v_cliente_existente
--    FROM clientes
--    WHERE id_cliente = p_id_cliente;

--    IF v_cliente_existente = 0 THEN
        -- Insertar error
--        INSERT INTO error (
--            operacion,
--            id_cliente,
--            f_error,
--            motivo
--        )
--        VALUES (
--            'nuevo llamado',
--            p_id_cliente,
--            NOW(),
--           'id de cliente no válido'
--        );

--        RETURN -1;
--    END IF;

    -- Insertar en cola_atencion
--    INSERT INTO cola_atencion (
--        id_cliente,
--        f_inicio_llamado,
--        estado
--    )
--    VALUES (
--        p_id_cliente,
--        NOW(),
--        'esperando'
--    )
--    RETURNING id_cola_atencion INTO v_id_cola_atencion;

--    RETURN v_id_cola_atencion;
--END;
--$$;
