package main

import (
    "database/sql"
    "fmt"
    _ "github.com/lib/pq"
    "log"
)

func main() {

         var opcion int

         for opcion != 9 {
         	fmt.Println("elegi una opcion: ")
         	fmt.Println("1. crear BD")
         	fmt.Println("2. crear Tablas")
         	fmt.Println("3. agregar PKs y FKs")
         	fmt.Println("4. eliminar PKs y FKs")
         	fmt.Println("5. cargar datos")
         	fmt.Println("6. crear sp y trigger")
         	fmt.Println("7. probar datos")
            fmt.Println("8. boltdb")
         	fmt.Println("9 salir")
         	fmt.Println("ingrese una opcion: ")
         	fmt.Scanf("%d", &opcion)

         	switch {
         		case opcion == 1:
         		     crearDB()
         		case opcion == 2:
         		     createTables()
         		case opcion == 3:
         		     createPK()
         		     createFK()
         		case opcion == 4:  
         		     eliminarFK()  
         		     eliminarPK()      		    
         	    case opcion == 5:
         	        cargarDatos()
         	    case opcion == 6:
         	        crearSP() 
         	        crearTriggers()
         	    case opcion == 7:
         	        probarDatos()
         	    case opcion == 8:
         	       
         	    case opcion == 9:
         	         fmt.Println("adios!")
         	         
         	    default:
         	         fmt.Println("la opcion ingresada no es valida, por favor ingrese otro numero")
     	            		   
         	}
         
         }
         
        }
func dbConnection()(*sql.DB, error){
    db, err := sql.Open("postgres", "user=postgres host=localhost dbname=deantueno_fernandez_saibur_zeolla_db2 sslmode=disable")
	if err != nil{
       log.Fatal(err)
	}
	return db, nil
}


func crearDB() {
	db, err := sql.Open("postgres", "user=postgres host=localhost dbname=postgres sslmode=disable")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	_, err = db.Exec("drop database if exists deantueno_fernandez_saibur_zeolla_db2")	
	if err != nil {
		log.Fatal(err)
	}

	_, err = db.Exec("create database deantueno_fernandez_saibur_zeolla_db2")	
		if err != nil {
			log.Fatal(err)
		}
	

	fmt.Println("Base de datos creada exitosamente")
}


func createTables() {
    db, err := dbConnection()
    	if err != nil {
    		log.Fatal(err)
    	}
    
    defer db.Close()

    _, err = db.Exec(`create table cliente (id_cliente int, nombre text, apellido text, dni int, fecha_nacimiento date, telefono int, email text);
    create table operadore (id_operadore int, nombre text, apellido text, dni int, fecha_ingreso date, disponible boolean);
    create table cola_atencion (id_cola_atencion int, id_cliente int, f_inicio_llamado timestamp, id_operadore int, f_inicio_atencion timestamp, f_fin_atencion timestamp, estado char(15));
    create table tramite (id_tramite int, id_cliente int, id_cola_atencion int, tipo_tramite char(10), f_inicio_gestion timestamp, descripcion text, f_fin_gestion timestamp, respuesta text, estado char(15));
    create table rendimiento_operadore (id_operadore int, fecha_atencion date, duracion_total_atenciones interval, cantidad_total_atenciones int, duracion_promedio_total_atenciones interval, duracion_atenciones_finalizadas interval, cantidad_atenciones_finalizadas int, duracion_promedio_atenciones_finalizadas interval, duracion_atenciones_desistidas interval, cantidad_atenciones_desistidas int, duracion_promedio_atenciones_desistidas interval);
    create table error (id_error int, operacion char(15), id_cliente int, id_cola_atencion int, tipo_tramite char(10), id_tramite int, estado_cierre_tramite char(15), f_error timestamp, motivo varchar(80));
    create table envio_email (id_email int, f_generacion timestamp, email_cliente text, asunto text, cuerpo text, f_envio timestamp, estado char(10));
    create table datos_de_prueba(id_orden int, operacion char(16), id_cliente int, id_cola_atencion int, tipo_tramite char(10), descripcion_tramite text, id_tramite int, estado_cierre_tramite char(15), respuesta_tramite text) 
    `)
    
    if err != nil {
        log.Fatal(err)
    }
    defer db.Close()

    fmt.Println("tablas creadas exitosamente.")

   }


func createPK() {
     db, err := dbConnection()    
         if err != nil {
        log.Fatal(err)
    }
    defer db.Close()

    
   _, err = db.Exec(`
		alter table cliente add constraint cliente_pk primary key (id_cliente);
		alter table operadore  add constraint operadore_pk primary key (id_operadore);
		alter table cola_atencion add constraint cola_atencion_pk primary key (id_cola_atencion);
		alter table tramite  add constraint tramite_pk primary key (id_tramite);
		alter table rendimiento_operadore  add constraint rendimiento_operadore_pk primary key (id_operadore, fecha_atencion);
		alter table error  add constraint error_pk primary key (id_error);
		alter table envio_email  add constraint envio_email_pk primary key (id_email);
		alter table datos_de_prueba  add constraint datos_de_prueba_pk primary key (id_orden);
	`)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("pks creadas exitosamente.")
}


func createFK() {
    db, err := dbConnection()
    if err != nil {
        log.Fatal(err)
    }
    defer db.Close()

   _, err = db.Exec(`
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
	`)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("fks creadas exitosamente.")
}



func eliminarFK() {
    db, err := dbConnection()
    if err != nil {
        log.Fatal(err)
    }
    defer db.Close()
    _, err = db.Exec(`
		alter table cola_atencion drop constraint fk_cola_cliente restrict;
		alter table cola_atencion drop constraint fk_cola_operadore restrict;
		alter table tramite drop constraint fk_tramite_cliente restrict;
		alter table tramite drop constraint fk_tramite_cola restrict;
		alter table rendimiento_operadore drop constraint fk_rendimiento_operadore restrict;
		alter table error drop constraint fk_error_cliente restrict;
		alter table error drop constraint fk_error_cola restrict;
		alter table error drop constraint fk_error_tramite restrict;
		alter table datos_de_prueba drop constraint fk_dp_cliente restrict;
		alter table datos_de_prueba drop constraint fk_dp_cola restrict;
		alter table datos_de_prueba drop constraint fk_dp_tramite restrict;
	`)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("fks eliminadas.")
}

func eliminarPK() {
    db, err := dbConnection()
    if err != nil {
        log.Fatal(err)
    }
    defer db.Close()

   _, err = db.Exec(`
		alter table cliente drop constraint cliente_pk restrict;
		alter table operadore drop constraint operadore_pk restrict;
		alter table cola_atencion drop constraint cola_atencion_pk restrict;
		alter table tramite drop constraint tramite_pk restrict;
		alter table rendimiento_operadore drop constraint rendimiento_operadore_pk restrict;
		alter table error drop constraint error_pk restrict;
		alter table envio_email drop constraint envio_email_pk restrict;
		alter table datos_de_prueba drop constraint datos_de_prueba_pk restrict;
	`)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("pks eliminadas.")
}


func cargarDatos() {
    db, err := dbConnection()
    if err != nil {
        log.Fatal(err)
    }
    defer db.Close()

    _, err = db.Exec(`insert into cliente (id_cliente, nombre, apellido, dni, fecha_nacimiento, telefono, email) values (1, 'ken', 'thompson', 5153057, '1995-05-05', '1528897948', 'ken@thompson.org');
                      insert into cliente (id_cliente, nombre, apellido, dni, fecha_nacimiento, telefono, email) values (2, 'dennis', 'ritchie', 25610126, '1955-04-11', '1578115045', 'dennis@ritchie.org');
                      insert into cliente (id_cliente, nombre, apellido, dni, fecha_nacimiento, telefono, email) values (3, 'donald', 'knuth', 9168297, '1984-04-05', '1527806005', 'don@knuth.org');
                      insert into cliente (id_cliente, nombre, apellido, dni, fecha_nacimiento, telefono, email) values (4, 'rob', 'pike', 4915593, '1946-08-16', '1511149719', 'rob@pike.org');
                      insert into cliente (id_cliente, nombre, apellido, dni, fecha_nacimiento, telefono, email) values (5, 'douglas', 'mcilroy', 33187055, '19390609', '1596250245', 'douglas@mcilroy.org');
                      insert into cliente (id_cliente, nombre, apellido, dni, fecha_nacimiento, telefono, email) values (6, 'brian', 'kernighan', 13897948, '19921122', '1564106066', 'brian@kernighan.org');
                      insert into cliente (id_cliente, nombre, apellido, dni, fecha_nacimiento, telefono, email) values (7, 'bill', 'joy', 34115045, '1954-02-04', '1542158655', 'bill@joy.org');
                      insert into cliente (id_cliente, nombre, apellido, dni, fecha_nacimiento, telefono, email) values (8, 'marshall kirk', 'mckusick', 9806005, '1995-12-27', '1551974379', 'marshall_kirk@mckusick.org');
                      insert into cliente (id_cliente, nombre, apellido, dni, fecha_nacimiento, telefono, email) values (9, 'theo', 'de raadt', 5149719, '1950-02-07', '1564709444', 'theo@deraadt.org');
                      insert into cliente (id_cliente, nombre, apellido, dni, fecha_nacimiento, telefono, email) values (10, 'cristina', 'kirchner', 6250245, '1990-08-17', '1552910113', 'cfk@fpv.gov.ar');
                      insert into cliente (id_cliente, nombre, apellido, dni, fecha_nacimiento, telefono, email) values (11, 'diego', 'maradona', 19158655, '1985-02-27', '1533614854', 'diego@dios.com.ar');
                      insert into cliente (id_cliente, nombre, apellido, dni, fecha_nacimiento, telefono, email) values (12, 'martín', 'palermo', 5974379, '1918-06-09', '1598773169', 'martin@palermo.com.ar');
                      insert into cliente (id_cliente, nombre, apellido, dni, fecha_nacimiento, telefono, email) values (13, 'guillermo', 'barros schelotto', 3910113, '1982-05-03', '1550205695', 'guille@melli.com.ar');
                      insert into cliente (id_cliente, nombre, apellido, dni, fecha_nacimiento, telefono, email) values (14, 'susú', 'pecoraro', 7547862, '1935-04-03', '1566959505', 'susu@pecoraro.com.ar');
                      insert into cliente (id_cliente, nombre, apellido, dni, fecha_nacimiento, telefono, email) values (15, 'norma', 'aleandro', 26614854, '1992-03-18', '1591554115', 'norma@aleandro.com.ar');
                      insert into cliente (id_cliente, nombre, apellido, dni, fecha_nacimiento, telefono, email) values (16, 'soledad', 'silveyra', 7773169, '1957-07-28', '1591844522', 'sole@silveyra.com.ar');
                      insert into cliente (id_cliente, nombre, apellido, dni, fecha_nacimiento, telefono, email) values (17, 'libertad', 'lamarque', 32205695, '1971-03-07', '1563639690', 'libertad@lamarque.com.ar');
                      insert into cliente (id_cliente, nombre, apellido, dni, fecha_nacimiento, telefono, email) values (18, 'ana maría', 'picchio', 19020903, '1946-08-06', '1548192117', 'ana.maria@picchio.com.ar');
                      insert into cliente (id_cliente, nombre, apellido, dni, fecha_nacimiento, telefono, email) values (19, 'niní', 'marshall', 10535508, '1951-09-07', '1597996045', 'nini@marshall.com');
                      insert into cliente (id_cliente, nombre, apellido, dni, fecha_nacimiento, telefono, email) values (20, 'claudia', 'lapacó', 30934609, '1961-08-03', '1520054879', 'claudia@lapaco.com.ar');

                      insert into datos_de_prueba (id_orden, operacion, id_cliente) values (1,'nuevo llamado', 21);
                      insert into datos_de_prueba (id_orden, operacion, id_cliente) values (2,'nuevo llamado', 4);
                      insert into datos_de_prueba (id_orden, operacion) values (3,'atencion llamado');
                      insert into datos_de_prueba (id_orden, operacion) values (4,'atencion llamado');
                      insert into datos_de_prueba (id_orden, operacion, id_cliente) values (5,'nuevo llamado', 8);
                      insert into datos_de_prueba (id_orden, operacion, id_cliente) values (6,'nuevo llamado', 12);
                      insert into datos_de_prueba (id_orden, operacion, id_cliente) values (7,'nuevo llamado', 16);
                      insert into datos_de_prueba (id_orden, operacion, id_cola_atencion) values (8,'baja llamado', 2);
                      insert into datos_de_prueba (id_orden, operacion, id_cola_atencion) values (9,'baja llamado', 2);
                      insert into datos_de_prueba (id_orden, operacion, id_cliente) values (10, 'nuevo llamado', 20);
                      insert into datos_de_prueba (id_orden, operacion, id_cola_atencion, tipo_tramite, descripcion_tramite) values (11, 'alta tramite', 1, 'consulta', '¿Es posible suspender temporalmente el servicio por 2 meses? (vacaciones)');
                      insert into datos_de_prueba (id_orden, operacion, id_cola_atencion, tipo_tramite, descripcion_tramite) values (12, 'alta tramite', 1, 'reclamo', 'El monto de la última factura fue debitado dos veces en la tarjeta de crédito');
                      insert into datos_de_prueba (id_orden, operacion) values (13, 'atencion llamado');
                      insert into datos_de_prueba (id_orden, operacion) values (14, 'atencion llamado');
                      insert into datos_de_prueba (id_orden, operacion) values (15, 'atencion llamado');
                      insert into datos_de_prueba (id_orden, operacion, id_cola_atencion) values (16, 'fin llamado', 1);
                      insert into datos_de_prueba (id_orden, operacion) values (17, 'atencion llamado');
                      insert into datos_de_prueba (id_orden, operacion, id_cola_atencion) values (18, 'baja llamado', 3);
                      insert into datos_de_prueba (id_orden, operacion, id_tramite, estado_cierre_tramite, respuesta_tramite) values (19, 'cierre tramite', 2, 'rechazado', 'Los dos cobros corresponden a facturas de meses diferentes');
                      insert into datos_de_prueba (id_orden, operacion, id_tramite, estado_cierre_tramite, respuesta_tramite) values (20, 'cierre tramite', 1, 'solucionado', 'Es posible suspender el servicio, avisando con 20 días de anticipación.');
                      insert into datos_de_prueba (id_orden, operacion, id_cola_atencion) values (21, 'fin llamado', 4);
                      insert into datos_de_prueba (id_orden, operacion, id_cola_atencion) values (22, 'fin llamado', 5);

                      insert into operadore (id_operadore, nombre, apellido, dni, fecha_ingreso, disponible) values (1, 'wilhelm', 'steinitz', 5053058, '2018-05-14', true);
                      insert into operadore (id_operadore, nombre, apellido, dni, fecha_ingreso, disponible) values (2, 'emanuel', 'lasker', 24610127, '2018-12-24', true);
                      insert into operadore (id_operadore, nombre, apellido, dni, fecha_ingreso, disponible) values (3, 'jose raul', 'capablanca', 9068298, '2019-11-19', true);
                      

                      `)

    if err != nil {
        log.Fatal(err)
    }
    fmt.Println("tablas cargadas")

}

func crearSP() {
	sp_ingresarLlamado()
	
	fmt.Println("Stored procedures creados")
}


func crearTriggers(){

	fmt.Println("Triggers creados")
}

func probarDatos() {
	db, err := dbConnection()
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	rows, err := db.Query("SELECT operacion, id_cliente, id_cola_atencion, tipo_tramite, descripcion_tramite, id_tramite, estado_cierre_tramite, respuesta_tramite FROM datos_de_prueba ORDER BY id_orden")
	if err != nil {
		log.Fatal(err)
	}
	defer rows.Close()

	for rows.Next() {
		var operacion sql.NullString
		var idCliente, idCola, idTramite sql.NullInt64
		var tipo, descripcion, estadoCierre, respuesta sql.NullString

		err := rows.Scan(&operacion, &idCliente, &idCola, &tipo, &descripcion, &idTramite, &estadoCierre, &respuesta)
		if err != nil {
			log.Println("Error leyendo fila:", err)
			continue
		}

		if !operacion.Valid {
			log.Println("Operacion nula, fila saltada")
			continue
		}

		switch operacion.String {
		case "nuevo llamado":
			if idCliente.Valid {
				result := ingresarLlamado(int(idCliente.Int64))
				fmt.Printf("Nuevo llamado ingresado para cliente %d, id de cola: %d\n", idCliente.Int64, result)
			} else {
				log.Println("Falta id_cliente para nuevo llamado")
			}

		case "baja llamado":
			if idCola.Valid {
				result := desistirLlamado(int(idCola.Int64))
				fmt.Printf("Baja llamado para cola %d: %v\n", idCola.Int64, result)
			} else {
				log.Println("Falta id_cola_atencion para baja llamado")
			}

		case "atencion llamado":
			result := atenderLlamado()
			fmt.Printf("Atencion llamado resultado: %v\n", result)

		case "alta tramite":
			if idCola.Valid && tipo.Valid && descripcion.Valid {
				idTram := altaTramite(int(idCola.Int64), tipo.String, descripcion.String)
				fmt.Printf("Alta tramite creada con id: %d\n", idTram)
			} else {
				log.Println("Faltan datos para alta tramite")
			}

		case "fin llamado":
			if idCola.Valid {
				result := finalizarLlamado(int(idCola.Int64))
				fmt.Printf("Fin llamado resultado para cola %d: %v\n", idCola.Int64, result)
			} else {
				log.Println("Falta id_cola_atencion para fin llamado")
			}

		case "cierre tramite":
			if idTramite.Valid && estadoCierre.Valid && respuesta.Valid {
				result := cerrarTramite(int(idTramite.Int64), estadoCierre.String, respuesta.String)
				fmt.Printf("Cierre tramite resultado para tramite %d: %v\n", idTramite.Int64, result)
			} else {
				log.Println("Faltan datos para cierre tramite")
			}

		default:
			log.Println("Operacion desconocida:", operacion.String)
		}
	}

	if err := rows.Err(); err != nil {
		log.Fatal(err)
	}
}


func sp_ingresarLlamado() {
	db, err := dbConnection()
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	_, err = db.Exec(`

	create or replace function sp_ingresar_llamado(_id_cliente int)
	returns int as $$
	declare
		v_id_cola int;
		aux record;
	begin
		select id_cliente from cliente where id_cliente = _id_cliente into aux;

		if not found then
			insert into error (
				operacion, id_cliente, f_error, motivo
			) values (
				'nuevo llamado', _id_cliente, current_timestamp, '?id de cliente no válido'
			);
			return -1;
		end if;

		insert into cola_atencion (
			id_cliente, f_inicio_llamado, estado
		) values (
			_id_cliente, current_timestamp, 'en espera'
		)
		returning id_cola_atencion into v_id_cola;

		return v_id_cola;
	end;
	$$ language plpgsql;

	`)
	if err != nil {
		log.Fatal("Error creando SP sp_ingresar_llamado:", err)
	}
}

func ingresarLlamado(idCliente int) int {
	db, err := dbConnection()
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	var resultado int
	err = db.QueryRow("SELECT sp_ingresar_llamado($1)", idCliente).Scan(&resultado)
	if err != nil {
		log.Fatal("Error al ejecutar sp_ingresar_llamado:", err)
	}

	return resultado
}

func desistirLlamado(idCola int) bool {
	db, err := dbConnection()
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	var resultado bool
	err = db.QueryRow("select sp_desistir_llamado($1)", idCola).Scan(&resultado)
	if err != nil {
		log.Fatal("Error al ejecutar SP:", err)
	}
	return resultado
}

func atenderLlamado() bool {
	db, err := dbConnection()
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	var resultado bool
	err = db.QueryRow("select sp_atender_llamado()").Scan(&resultado)
	if err != nil {
		log.Fatal("Error al ejecutar SP:", err)
	}
	return resultado
}

func altaTramite(idCola int, tipo string, descripcion string) int {
	db, err := dbConnection()
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	var idTramite int
	err = db.QueryRow("select sp_alta_tramite($1, $2, $3)", idCola, tipo, descripcion).Scan(&idTramite)
	if err != nil {
		log.Fatal("Error al ejecutar SP:", err)
	}
	return idTramite
}

func finalizarLlamado(idCola int) bool {
	db, err := dbConnection()
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	var resultado bool
	err = db.QueryRow("select sp_finalizar_llamado($1)", idCola).Scan(&resultado)
	if err != nil {
		log.Fatal("Error al ejecutar SP:", err)
	}
	return resultado
}

func cerrarTramite(idTramite int, estado string, respuesta string) bool {
	db, err := dbConnection()
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	var resultado bool
	err = db.QueryRow("select sp_cerrar_tramite($1, $2, $3)", idTramite, estado, respuesta).Scan(&resultado)
	if err != nil {
		log.Fatal("Error al ejecutar SP:", err)
	}
	return resultado
}

func enviarEmailAClientes() {
	db, err :=dbConnection()
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	tx, err := db.Begin()
	if err != nil {
		log.Printf("Error al iniciar la transaccion: %v", err)
		return
	}
	defer tx.Rollback()

	rows, err := tx.Query(`
		select id_email, email_cliente, asunto, cuerpo, estado
		from envio_email
		where estado = 'pendiente'
		for update skip locked
	`)
	if err !=nil {
		log.Printf("Error al obtener emails pendientes: %v", err)
		return

	}
	defer rows.Close()


	for rows.Next() {
		var (
			idEmail int
			emailCliente string
			asunto string
			cuerpo string 
			estado string

		)
		err = rows.Scan(&idEmail, &emailCliente, &asunto, &cuerpo, &estado)
		if err !=nil {
			log.Printf("Error al leer email id %d: %v", idEmail, err)
			continue

		}

		log.Printf("Enviando email a %s asunto: %s ", emailCliente, asunto)

		_, err = tx.Exec(`
			update envio_email
			set estado = 'enviado',
			   f_envio = current_timestamp
			where id_email = $1 and estado = 'pendiente'   
		
		`, idEmail)

		if err != nil {
			log.Printf("Error al actualizar estado del email %d: %v", idEmail, err)
			continue

		}

	}

	if err := tx.Commit(); err != nil {
		log.Printf("Error al confirmar transaccion: %v", err)
		return

	}

	log.Println("Procesamiento de emails completado exitosamente")

}

