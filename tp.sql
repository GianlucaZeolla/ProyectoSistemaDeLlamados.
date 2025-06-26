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

--tabla datos de prueba

create table datos_de_prueba(
	id_orden int,
	operacion char(15),
	id_cliente int,
	id_cola_atencion int,
	tipo_tramite char(10),
	descripcion_tramite text,
	id_tramite int,
	estado_cierre_tramite char(15),
	respuesta_tramite text
)




--Claves Pk, Fk

    alter table cliente add constraint cliente_pk primary key (id_cliente);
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
	
--carga de datos

    insert into datos_de_prueba (id_orden, operacion, id_cliente, id_cola_atencion, tipo_tramite, descripcion_tramite,
        id_tramite, estado_cierre_tramite, respuesta_tramite)
        
    values
    -- Pruebas de ingreso de llamado
    (1, 'nuevo llamado', 1, null, null, null, null, null, null),
    (2, 'nuevo llamado', 2, null, null, null, null, null, null),
    (3, 'nuevo llamado', 999, null, null, null, null, null, null),
    
    insert into cliente (id_cliente, nombre, apellido, dni, fecha_nacimiento, telefono, email) values (1, 'ken', 'thompson', 5153057, '1995-05-05', '15-2889-7948', 'ken@thompson.org');
    insert into cliente (id_cliente, nombre, apellido, dni, fecha_nacimiento, telefono, email) values (2, 'dennis', 'ritchie', 25610126, '1955-04-11', '15-7811-5045', 'dennis@ritchie.org');
    insert into cliente (id_cliente, nombre, apellido, dni, fecha_nacimiento, telefono, email) values (3, 'donald', 'knuth', 9168297, '1984-04-05', '15-2780-6005', 'don@knuth.org');
    insert into cliente (id_cliente, nombre, apellido, dni, fecha_nacimiento, telefono, email) values (4, 'rob', 'pike', 4915593, '1946-08-16', '15-1114-9719', 'rob@pike.org');
    insert into cliente (id_cliente, nombre, apellido, dni, fecha_nacimiento, telefono, email) values (5, 'douglas', 'mcilroy', 33187055, '1939-06-09', '15-9625-0245', 'douglas@mcilroy.org');
    insert into cliente (id_cliente, nombre, apellido, dni, fecha_nacimiento, telefono, email) values (6, 'brian', 'kernighan', 13897948, '1992-11-22', '15-6410-6066', 'brian@kernighan.org');
    insert into cliente (id_cliente, nombre, apellido, dni, fecha_nacimiento, telefono, email) values (7, 'bill', 'joy', 34115045, '1954-02-04', '15-4215-8655', 'bill@joy.org');
    insert into cliente (id_cliente, nombre, apellido, dni, fecha_nacimiento, telefono, email) values (8, 'marshall kirk', 'mckusick', 9806005, '1995-12-27', '15-5197-4379', 'marshall_kirk@mckusick.org');
    insert into cliente (id_cliente, nombre, apellido, dni, fecha_nacimiento, telefono, email) values (9, 'theo', 'de raadt', 5149719, '1950-02-07', '15-6470-9444', 'theo@deraadt.org');
    insert into cliente (id_cliente, nombre, apellido, dni, fecha_nacimiento, telefono, email) values (10, 'cristina', 'kirchner', 6250245, '1990-08-17', '15-5291-0113', 'cfk@fpv.gov.ar');
    insert into cliente (id_cliente, nombre, apellido, dni, fecha_nacimiento, telefono, email) values (11, 'diego', 'maradona', 19158655, '1985-02-27', '15-3361-4854', 'diego@dios.com.ar');
    insert into cliente (id_cliente, nombre, apellido, dni, fecha_nacimiento, telefono, email) values (12, 'martín', 'palermo', 5974379, '1918-06-09', '15-9877-3169', 'martin@palermo.com.ar');
    insert into cliente (id_cliente, nombre, apellido, dni, fecha_nacimiento, telefono, email) values (13, 'guillermo', 'barros schelotto', 3910113, '1982-05-03', '15-5020-5695', 'guille@melli.com.ar');
    insert into cliente (id_cliente, nombre, apellido, dni, fecha_nacimiento, telefono, email) values (14, 'susú', 'pecoraro', 7547862, '1935-04-03', '15-6695-9505', 'susu@pecoraro.com.ar');
    insert into cliente (id_cliente, nombre, apellido, dni, fecha_nacimiento, telefono, email) values (15, 'norma', 'aleandro', 26614854, '1992-03-18', '15-9155-4115', 'norma@aleandro.com.ar');
    insert into cliente (id_cliente, nombre, apellido, dni, fecha_nacimiento, telefono, email) values (16, 'soledad', 'silveyra', 7773169, '1957-07-28', '15-9184-4522', 'sole@silveyra.com.ar');
    insert into cliente (id_cliente, nombre, apellido, dni, fecha_nacimiento, telefono, email) values (17, 'libertad', 'lamarque', 32205695, '1971-03-07', '15-6363-9690', 'libertad@lamarque.com.ar');
    insert into cliente (id_cliente, nombre, apellido, dni, fecha_nacimiento, telefono, email) values (18, 'ana maría', 'picchio', 19020903, '1946-08-06', '15-4819-2117', 'ana.maria@picchio.com.ar');
    insert into cliente (id_cliente, nombre, apellido, dni, fecha_nacimiento, telefono, email) values (19, 'niní', 'marshall', 10535508, '1951-09-07', '15-9799-6045', 'nini@marshall.com');
    insert into cliente (id_cliente, nombre, apellido, dni, fecha_nacimiento, telefono, email) values (20, 'claudia', 'lapacó', 30934609, '1961-08-03');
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

-------------------------------------------------------------------
-- stored procedures--

create or replace function sp_ingresar_llamado(_id_cliente int)
returns int as $$

declare
	v_id_cola int;
	aux record;

begin
	-- verificar si el cliente existe
	select id_cliente from cliente where id_cliente = _id_cliente into aux;

	if not found then
		insert into error (
			operacion, id_cliente, f_error, motivo
		) values (
			'nuevo llamado', _id_cliente, current_timestamp, '?id de cliente no válido'
		);
		return -1;
	end if;

	-- insertar llamado en cola
	insert into cola_atencion (
		id_cliente, f_inicio_llamado, estado
	) values (
		_id_cliente, current_timestamp, 'en espera'
	)
	returning id_cola_atencion into v_id_cola;

	return v_id_cola;

end;

$$ language plpgsql;

-------------------------------------------------------------------
create or replace function sp_desistir_llamado(_id_cola int)
returns boolean as $$

declare
	aux record;

begin
	-- buscar estado actual y cliente
	select estado, id_cliente from cola_atencion where id_cola_atencion = _id_cola into aux;

	if not found then
		insert into error (
			operacion, id_cola_atencion, f_error, motivo
		) values (
			'baja llamado', _id_cola, current_timestamp, '?id de cola de atención no válido'
		);
		return false;
	end if;

	if aux.estado not in ('en espera', 'en linea') then
		insert into error (
			operacion, id_cliente, id_cola_atencion, f_error, motivo
		) values (
			'baja llamado', aux.id_cliente, _id_cola, current_timestamp,
			'?el llamado no está en espera ni en línea'
		);
		return false;
	end if;

	update cola_atencion
	set estado = 'desistido',
		f_fin_atencion = case when aux.estado = 'en linea' then current_timestamp else f_fin_atencion end
	where id_cola_atencion = _id_cola;

	return true;

end;

$$ language plpgsql;

-------------------------------------------------------------------
create or replace function sp_atender_llamado()
returns boolean as $$

declare
	aux_cola record;
	aux_op record;

begin
	-- obtener primer llamado en espera
	select * from cola_atencion
	where estado = 'en espera'
	order by f_inicio_llamado
	limit 1
	into aux_cola;

	if not found then
		insert into error (
			operacion, f_error, motivo
		) values (
			'atencion llamado', current_timestamp, '?no existe ningún llamado en espera'
		);
		return false;
	end if;

	-- obtener operadore disponible
	select * from operadore
	where disponible = true
	limit 1
	into aux_op;

	if not found then
		insert into error (
			operacion, id_cliente, id_cola_atencion, f_error, motivo
		) values (
			'atencion llamado', aux_cola.id_cliente, aux_cola.id_cola_atencion,
			current_timestamp, '?no existe ningune operadore disponible'
		);
		return false;
	end if;

	-- actualizar operadore
	update operadore
	set disponible = false
	where id_operadore = aux_op.id_operadore;

	-- actualizar llamado
	update cola_atencion
	set id_operadore = aux_op.id_operadore,
		f_inicio_atencion = current_timestamp,
		estado = 'en linea'
	where id_cola_atencion = aux_cola.id_cola_atencion;

	return true;

end;

$$ language plpgsql;

-------------------------------------------------------------------
create or replace function sp_finalizar_llamado(_id_cola int)
returns boolean as $$

declare
	aux record;

begin
	select estado, id_cliente from cola_atencion where id_cola_atencion = _id_cola into aux;

	if not found then
		insert into error (
			operacion, id_cola_atencion, f_error, motivo
		) values (
			'fin llamado', _id_cola, current_timestamp, '?id de cola de atención no válido'
		);
		return false;
	end if;

	if aux.estado <> 'en linea' then
		insert into error (
			operacion, id_cliente, id_cola_atencion, f_error, motivo
		) values (
			'fin llamado', aux.id_cliente, _id_cola, current_timestamp,
			'?el llamado no está en línea'
		);
		return false;
	end if;

	update cola_atencion
	set estado = 'finalizado',
		f_fin_atencion = current_timestamp
	where id_cola_atencion = _id_cola;

	return true;

end;

$$ language plpgsql;

-------------------------------------------------------------------
create or replace function sp_alta_tramite(_id_cola int, _tipo char(10), _descripcion text)
returns int as $$

declare
	aux record;
	v_id_tramite int;

begin
	if _tipo not in ('consulta', 'reclamo') then
		insert into error (
			operacion, id_cola_atencion, tipo_tramite, f_error, motivo
		) values (
			'alta tramite', _id_cola, _tipo, current_timestamp,
			'?tipo de trámite no válido'
		);
		return -1;
	end if;

	select id_cliente, estado from cola_atencion
	where id_cola_atencion = _id_cola
	into aux;

	if not found or aux.estado = 'en espera' then
		insert into error (
			operacion, id_cola_atencion, tipo_tramite, f_error, motivo
		) values (
			'alta tramite', _id_cola, _tipo, current_timestamp,
			'?id de cola de atención no válido'
		);
		return -1;
	end if;

	insert into tramite (
		id_cliente, id_cola_atencion, tipo_tramite,
		f_inicio_gestion, descripcion, estado
	) values (
		aux.id_cliente, _id_cola, _tipo,
		current_timestamp, _descripcion, 'iniciado'
	)
	returning id_tramite into v_id_tramite;

	return v_id_tramite;

end;

$$ language plpgsql;

-------------------------------------------------------------------
create or replace function sp_cerrar_tramite(_id_tramite int, _estado_cierre char(15), _respuesta text)
returns boolean as $$

declare
	aux record;

begin
	if _estado_cierre not in ('solucionado', 'rechazado') then
		insert into error (
			operacion, id_tramite, estado_cierre_tramite, f_error, motivo
		) values (
			'cierre tramite', _id_tramite, _estado_cierre, current_timestamp,
			'?estado de cierre no válido'
		);
		return false;
	end if;

	select estado, id_cliente, id_cola_atencion from tramite
	where id_tramite = _id_tramite
	into aux;

	if not found then
		insert into error (
			operacion, id_tramite, estado_cierre_tramite, f_error, motivo
		) values (
			'cierre tramite', _id_tramite, _estado_cierre, current_timestamp,
			'?id de trámite no válido'
		);
		return false;
	end if;

	if aux.estado <> 'iniciado' then
		insert into error (
			operacion, id_tramite, estado_cierre_tramite, f_error, motivo
		) values (
			'cierre tramite', _id_tramite, _estado_cierre, current_timestamp,
			'?el trámite se encuentra cerrado'
		);
		return false;
	end if;

	update tramite
	set f_fin_gestion = current_timestamp,
		estado = _estado_cierre,
		respuesta = _respuesta
	where id_tramite = _id_tramite;

	return true;

end;

$$ language plpgsql;

-------------------------------------------------------------------
-- triggers--

create or replace function fn_tr_alta_tramite()
returns trigger as $$

declare
	aux_cliente record;

begin
	select * from cliente
	where id_cliente = new.id_cliente
	into aux_cliente;

	insert into envio_email (
		f_generacion,
		email_cliente,
		asunto,
		cuerpo,
		estado
	) values (
		current_timestamp,
		aux_cliente.email,
		'skynet - nuevo trámite: ' || new.id_tramite,
		'cliente: ' || aux_cliente.nombre || ' ' || aux_cliente.apellido || E'\n' ||
		'tipo: ' || new.tipo_tramite || E'\n' ||
		'inicio: ' || new.f_inicio_gestion || E'\n' ||
		'descripción: ' || new.descripcion,
		'pendiente'
	);

	return new;
end;

$$ language plpgsql;

create trigger tr_alta_tramite
after insert on tramite
for each row
execute function fn_tr_alta_tramite();

-------------------------------------------------------------------
create or replace function fn_tr_cierre_tramite()
returns trigger as $$

declare
	aux_cliente record;

begin
	select * from cliente
	where id_cliente = new.id_cliente
	into aux_cliente;

	insert into envio_email (
		f_generacion,
		email_cliente,
		asunto,
		cuerpo,
		estado
	) values (
		current_timestamp,
		aux_cliente.email,
		'skynet - cierre de trámite: ' || new.id_tramite,
		'cliente: ' || aux_cliente.nombre || ' ' || aux_cliente.apellido || E'\n' ||
		'tipo: ' || new.tipo_tramite || E'\n' ||
		'inicio: ' || new.f_inicio_gestion || E'\n' ||
		'fin: ' || new.f_fin_gestion || E'\n' ||
		'descripción: ' || new.descripcion || E'\n' ||
		'estado: ' || new.estado || E'\n' ||
		'respuesta: ' || new.respuesta,
		'pendiente'
	);

	return new;
end;

$$ language plpgsql;

create trigger tr_cierre_tramite
after update on tramite
for each row
when (old.estado = 'iniciado' and new.estado in ('solucionado', 'rechazado'))
execute function fn_tr_cierre_tramite();

-------------------------------------------------------------------
create or replace function fn_tr_rendimiento_operadore()
returns trigger as $$

declare
	v_fecha date := current_date;
	v_duracion interval;
	aux record;

begin
	if new.id_operadore is null then
		return new;
	end if;

	v_duracion := new.f_fin_atencion - new.f_inicio_atencion;

	select * from rendimiento_operadore
	where id_operadore = new.id_operadore
	  and fecha_atencion = v_fecha
	into aux;

	if not found then
		insert into rendimiento_operadore (
			id_operadore, fecha_atencion,
			duracion_total_atenciones, cantidad_total_atenciones,
			duracion_promedio_total_atenciones,
			duracion_atenciones_finalizadas, cantidad_atenciones_finalizadas,
			duracion_promedio_atenciones_finalizadas,
			duracion_atenciones_desistidas, cantidad_atenciones_desistidas,
			duracion_promedio_atenciones_desistidas
		) values (
			new.id_operadore, v_fecha,
			v_duracion, 1, v_duracion,
			case when new.estado = 'finalizado' then v_duracion else interval '0' end,
			case when new.estado = 'finalizado' then 1 else 0 end,
			case when new.estado = 'finalizado' then v_duracion else null end,
			case when new.estado = 'desistido' then v_duracion else interval '0' end,
			case when new.estado = 'desistido' then 1 else 0 end,
			case when new.estado = 'desistido' then v_duracion else null end
		);
	else
		update rendimiento_operadore
		set
			duracion_total_atenciones = aux.duracion_total_atenciones + v_duracion,
			cantidad_total_atenciones = aux.cantidad_total_atenciones + 1,
			duracion_promedio_total_atenciones =
				(aux.duracion_total_atenciones + v_duracion) / (aux.cantidad_total_atenciones + 1),
			duracion_atenciones_finalizadas = case
				when new.estado = 'finalizado' then aux.duracion_atenciones_finalizadas + v_duracion
				else aux.duracion_atenciones_finalizadas
			end,
			cantidad_atenciones_finalizadas = case
				when new.estado = 'finalizado' then aux.cantidad_atenciones_finalizadas + 1
				else aux.cantidad_atenciones_finalizadas
			end,
			duracion_promedio_atenciones_finalizadas = case
				when new.estado = 'finalizado' then
					(aux.duracion_atenciones_finalizadas + v_duracion) / (aux.cantidad_atenciones_finalizadas + 1)
				else aux.duracion_promedio_atenciones_finalizadas
			end,
			duracion_atenciones_desistidas = case
				when new.estado = 'desistido' then aux.duracion_atenciones_desistidas + v_duracion
				else aux.duracion_atenciones_desistidas
			end,
			cantidad_atenciones_desistidas = case
				when new.estado = 'desistido' then aux.cantidad_atenciones_desistidas + 1
				else aux.cantidad_atenciones_desistidas
			end,
			duracion_promedio_atenciones_desistidas = case
				when new.estado = 'desistido' then
					(aux.duracion_atenciones_desistidas + v_duracion) / (aux.cantidad_atenciones_desistidas + 1)
				else aux.duracion_promedio_atenciones_desistidas
			end
		where id_operadore = new.id_operadore
		  and fecha_atencion = v_fecha;
	end if;

	return new;
end;

$$ language plpgsql;

create trigger tr_rendimiento_operadore
after update on cola_atencion
for each row
when (new.estado in ('finalizado', 'desistido') and old.estado <> new.estado)
execute function fn_tr_rendimiento_operadore();



----------------------------------------------------------------
create or replace function enviarEmailACliente()
returns boolean as $$

declare 
    v_email record;
	v_actualizado boolean := false;

begin

  
   begin
      for v_email in 
	  select id_email, email_cliente,asunto, cuerpo
	  from envio_email
	  where estado = 'pendiente'
	  for update skip locked

	    loop
         raise notice 'enviando email a %', v_email.email_cliente;
         update envio_email
         set estado = 'enviado',
         f_envio = current_timestamp
         where id_email = v_email.id_email;
         v_actualizado :=true;

        end loop;


		return v_actualizado;

	exception 

	  when others then
	  	inserto into error (

			  operacion, f_error,motivo

		  ) values (

			  'envio de emails', current_timestamp,
			  'error al procesar emails: ' || sqlerrm
		  );
		  return false;
	end;
end;

$$ lenguage plpgsql;
	     



		 

	    	

     

  





	 









end_loop;








