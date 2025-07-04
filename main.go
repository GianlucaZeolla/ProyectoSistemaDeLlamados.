package main

import (

    "database/sql"
    "fmt"
    _ "github.com/lib/pq"
    "log"
    "strings"
    
    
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
    create table error (id_error int, operacion char(20), id_cliente int, id_cola_atencion int, tipo_tramite char(10), id_tramite int, estado_cierre_tramite char(15), f_error timestamp, motivo varchar(80));
    create table envio_email (id_email int, f_generacion timestamp, email_cliente text, asunto text, cuerpo text, f_envio timestamp, estado char(10));
    create table datos_de_prueba(id_orden int, operacion char(20), id_cliente int, id_cola_atencion int, tipo_tramite char(20), descripcion_tramite text, id_tramite int, estado_cierre_tramite char(20), respuesta_tramite text) 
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
	sp_desistir_llamado()
	sp_atender_llamado()
	sp_finalizar_llamado()
	sp_alta_tramite()
	sp_cerrar_tramite()
	
	fmt.Println("Stored procedures creados")
}


func crearTriggers() {
    fn_tr_rendimiento_operadore()
    fn_tr_envio_emails()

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

        oper := strings.TrimSpace(operacion.String)

        switch oper {
        case "nuevo llamado":
            if idCliente.Valid {
                fmt.Printf("Procesando nuevo llamado para cliente %d\n", idCliente.Int64)
                result := ingresarLlamado(int(idCliente.Int64))
                fmt.Printf("Nuevo llamado ingresado con id cola: %d\n", result)
                fmt.Println("---------------------------------------")
            } else {
                log.Println("Falta id_cliente para nuevo llamado")
            }

        case "baja llamado":
            if idCola.Valid {
                fmt.Printf("Procesando baja llamado para cola %d\n", idCola.Int64)
                result := desistirLlamado(int(idCola.Int64))
                fmt.Printf("Baja llamado resultado: %v\n", result)
                fmt.Println("---------------------------------------")
            } else {
                log.Println("Falta id_cola_atencion para baja llamado")
            }

        case "atencion llamado":
            fmt.Println("Procesando atención llamado")
            result := atenderLlamado()
            fmt.Printf("Atencion llamado resultado: %v\n", result)
            fmt.Println("---------------------------------------")

        case "alta tramite":
            if idCola.Valid && tipo.Valid && descripcion.Valid {
                fmt.Printf("Procesando alta tramite para cola %d, tipo %s\n", idCola.Int64, tipo.String)
                idTram := altaTramite(int(idCola.Int64), tipo.String, descripcion.String)
                fmt.Printf("Alta tramite creada con id: %d\n", idTram)
                fmt.Println("---------------------------------------")
            } else {
                log.Println("Faltan datos para alta tramite")
            }

        case "fin llamado":
            if idCola.Valid {
                fmt.Printf("Procesando fin llamado para cola %d\n", idCola.Int64)
                result := finalizarLlamado(int(idCola.Int64))
                fmt.Printf("Fin llamado resultado: %v\n", result)
                fmt.Println("---------------------------------------")
            } else {
                log.Println("Falta id_cola_atencion para fin llamado")
            }

        case "cierre tramite":
            if idTramite.Valid && estadoCierre.Valid && respuesta.Valid {
                fmt.Printf("Procesando cierre tramite %d con estado %s\n", idTramite.Int64, estadoCierre.String)
                result := cerrarTramite(int(idTramite.Int64), estadoCierre.String, respuesta.String)
                fmt.Printf("Cierre tramite resultado: %v\n", result)
                fmt.Println("---------------------------------------")
            } else {
                log.Println("Faltan datos para cierre tramite")
            }

        default:
            log.Println("Operacion desconocida:", oper)
        }
    }

    if err := rows.Err(); err != nil {
        log.Fatal(err)
    }
}


func ingresarLlamado(idCliente int) int {
    db, err := dbConnection()
    if err != nil {
        log.Fatal("Error al conectar a la base de datos:", err)
    }
    defer db.Close()

    var idCola int
    err = db.QueryRow("SELECT sp_ingresar_llamado($1)", idCliente).Scan(&idCola)
    if err != nil {
        log.Println("Error al ejecutar sp_ingresar_llamado:", err)
        return -1 
    }

    return idCola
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


//sp

func sp_ingresarLlamado() {
	db, err := dbConnection()
	if err != nil {
		log.Fatal("Error de conexión:", err)
	}
	defer db.Close()

	_, err = db.Exec(`
	create or replace function sp_ingresar_llamado(_id_cliente int)
		returns int as $$
		declare
		    v_id_cola int;
		    v_id_error int;
		    aux record;
		begin
		    -- Verificar si existe el cliente
		    select id_cliente from cliente where id_cliente = _id_cliente into aux;
		
		    if not found then
		        -- Generar nuevo id_error
		        select coalesce(max(id_error), 0) + 1 into v_id_error from error;
		
		        insert into error (
		            id_error, operacion, id_cliente, f_error, motivo
		        ) values (
		            v_id_error, 'nuevo llamado', _id_cliente, current_timestamp, '?id de cliente no válido'
		        );
		        return -1;
		    end if;
		
		    -- Generar nuevo id_cola_atencion
		    select coalesce(max(id_cola_atencion), 0) + 1 into v_id_cola from cola_atencion;
		
		    insert into cola_atencion (
		        id_cola_atencion, id_cliente, f_inicio_llamado, estado
		    ) values (
		        v_id_cola, _id_cliente, current_timestamp, 'en espera'
		    );
		
		    return v_id_cola;
		end;
		$$ language plpgsql;
	`)
	
	if err != nil {
		log.Fatal("Error creando SP ingresar_llamado:", err)
	}
	
}

func sp_desistir_llamado() {
	db, err := dbConnection()
	if err != nil {
		log.Fatal("Error de conexión:", err)
	}
	defer db.Close()

    _, err = db.Exec(`
	create or replace function sp_desistir_llamado(_id_cola int)
	returns boolean as $$
	declare
		aux record;
		v_new_id int;
	begin
		-- buscar estado actual y cliente
		select estado, id_cliente from cola_atencion where id_cola_atencion = _id_cola into aux;
	
		if not found then
			select coalesce(max(id_error), 0) + 1 into v_new_id from error;
	
			insert into error (
				id_error, operacion, id_cola_atencion, f_error, motivo
			) values (
				v_new_id, 'baja llamado', _id_cola, current_timestamp, '?id de cola de atención no válido'
			);
			return false;
		end if;
	
		if aux.estado not in ('en espera', 'en linea') then
			select coalesce(max(id_error), 0) + 1 into v_new_id from error;
	
			insert into error (
				id_error, operacion, id_cliente, id_cola_atencion, f_error, motivo
			) values (
				v_new_id, 'baja llamado', aux.id_cliente, _id_cola, current_timestamp,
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
	;`)

		if err != nil {
		log.Fatal("Error creando SP desistir llamado:", err)
	}
}	
	
func sp_atender_llamado() {
	db, err := dbConnection()
	if err != nil {
		log.Fatal("Error de conexión:", err)
	}
	defer db.Close()

		_, err = db.Exec(`
		create or replace function sp_atender_llamado()
		returns boolean as $$
		declare
			aux_cola record;
			aux_op record;
			v_new_id int;
		begin
			-- obtener primer llamado en espera
			select * from cola_atencion
			where estado = 'en espera'
			order by f_inicio_llamado
			limit 1
			into aux_cola;
		
			if not found then
				select coalesce(max(id_error), 0) + 1 into v_new_id from error;
		
				insert into error (
					id_error, operacion, f_error, motivo
				) values (
					v_new_id, 'atencion llamado', current_timestamp, '?no existe ningún llamado en espera'
				);
				return false;
			end if;
		
			-- obtener operadore disponible
			select * from operadore
			where disponible = true
			limit 1
			into aux_op;
		
			if not found then
				select coalesce(max(id_error), 0) + 1 into v_new_id from error;
		
				insert into error (
					id_error, operacion, id_cliente, id_cola_atencion, f_error, motivo
				) values (
					v_new_id, 'atencion llamado', aux_cola.id_cliente, aux_cola.id_cola_atencion,
					current_timestamp, '?no existe ningune operadore disponible'
				);
				return false;
			end if;
		
			update operadore
			set disponible = false
			where id_operadore = aux_op.id_operadore;
		
			update cola_atencion
			set id_operadore = aux_op.id_operadore,
				f_inicio_atencion = current_timestamp,
				estado = 'en linea'
			where id_cola_atencion = aux_cola.id_cola_atencion;
		
			return true;
		end;
		$$ language plpgsql;
		`)

		if err != nil {
		log.Fatal("Error creando SP atender_llamado:", err)
	}
}

	
func sp_finalizar_llamado() {
	db, err := dbConnection()
	if err != nil {
		log.Fatal("Error de conexión:", err)
	}
	defer db.Close()

		_, err = db.Exec(`
		create or replace function sp_finalizar_llamado(_id_cola int)
		returns boolean as $$
		declare
			aux record;
			v_new_id int;
		begin
			select estado, id_cliente from cola_atencion where id_cola_atencion = _id_cola into aux;
		
			if not found then
				select coalesce(max(id_error), 0) + 1 into v_new_id from error;
		
				insert into error (
					id_error, operacion, id_cola_atencion, f_error, motivo
				) values (
					v_new_id, 'fin llamado', _id_cola, current_timestamp, '?id de cola de atención no válido'
				);
				return false;
			end if;
		
			if aux.estado <> 'en linea' then
				select coalesce(max(id_error), 0) + 1 into v_new_id from error;
		
				insert into error (
					id_error, operacion, id_cliente, id_cola_atencion, f_error, motivo
				) values (
					v_new_id, 'fin llamado', aux.id_cliente, _id_cola, current_timestamp,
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
		`)

		if err != nil {
		log.Fatal("Error creando SP finalizar_llamado:", err)
	}
}
	
func sp_alta_tramite() {
	db, err := dbConnection()
	if err != nil {
		log.Fatal("Error de conexión:", err)
	}
	defer db.Close()

		_, err = db.Exec(`
		create or replace function sp_alta_tramite(_id_cola int, _tipo char(10), _descripcion text)
		returns int as $$
		declare
		  aux record;
		  v_id_tramite int;
		  v_new_id int;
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
		
		  -- Generar nuevo id_tramite manualmente
		  select coalesce(max(id_tramite), 0) + 1 into v_new_id from tramite;
		
		  insert into tramite (
		    id_tramite, id_cliente, id_cola_atencion, tipo_tramite,
		    f_inicio_gestion, descripcion, estado
		  ) values (
		    v_new_id, aux.id_cliente, _id_cola, _tipo,
		    current_timestamp, _descripcion, 'iniciado'
		  );
		
		  return v_new_id;
		end;
		$$ language plpgsql;
		`)
	
		if err != nil {
		log.Fatal("Error creando SP alta_tramite:", err)
	}
	}
	
func sp_cerrar_tramite() {
	db, err := dbConnection()
	if err != nil {
		log.Fatal("Error de conexión:", err)
	}
	defer db.Close()

		_, err = db.Exec(`
		create or replace function sp_cerrar_tramite(_id_tramite int, _estado_cierre char(15), _respuesta text)
		returns boolean as $$
		declare
			aux record;
			v_new_id int;
		begin
			if _estado_cierre not in ('solucionado', 'rechazado') then
				select coalesce(max(id_error), 0) + 1 into v_new_id from error;
		
				insert into error (
					id_error, operacion, id_tramite, estado_cierre_tramite, f_error, motivo
				) values (
					v_new_id, 'cierre tramite', _id_tramite, _estado_cierre, current_timestamp,
					'?estado de cierre no válido'
				);
				return false;
			end if;
		
			select estado, id_cliente, id_cola_atencion from tramite
			where id_tramite = _id_tramite
			into aux;
		
			if not found then
				select coalesce(max(id_error), 0) + 1 into v_new_id from error;
		
				insert into error (
					id_error, operacion, id_tramite, estado_cierre_tramite, f_error, motivo
				) values (
					v_new_id, 'cierre tramite', _id_tramite, _estado_cierre, current_timestamp,
					'?id de trámite no válido'
				);
				return false;
			end if;
		
			if aux.estado <> 'iniciado' then
				select coalesce(max(id_error), 0) + 1 into v_new_id from error;
		
				insert into error (
					id_error, operacion, id_tramite, estado_cierre_tramite, f_error, motivo
				) values (
					v_new_id, 'cierre tramite', _id_tramite, _estado_cierre, current_timestamp,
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
		`)

		if err != nil {
		log.Fatal("Error creando SP cerrar_tramite:", err)
	}
}

func fn_tr_rendimiento_operadore() {
	db, err := dbConnection()
	if err != nil {
		log.Fatal("Error de conexión:", err)
	}
	defer db.Close()
	
_, err = db.Exec(`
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
         
         `)
	if err != nil {
		log.Fatal("Error creando SP cerrar_tramite:", err)
		
	}
}

func fn_tr_envio_emails() {
	db, err := dbConnection()
	if err != nil {
		log.Fatal("Error de conexión:", err)
	}
	defer db.Close()
	
_, err = db.Exec(`
         create or replace function fn_tr_envio_emails()
         returns trigger as $$
         declare
             cliente_record record;
             asunto text;
             cuerpo text;
         begin
             -- Obtener datos del cliente
             select * into cliente_record from cliente where id_cliente = new.id_cliente;
         
             -- Si es un insert: alta de trámite
             if tg_op = 'INSERT' then
                 asunto := 'Skynet - nuevo trámite: ' || new.id_tramite;
                 cuerpo := format(
                     'Cliente: %s %s (ID: %s)
         Tipo de trámite: %s
         Fecha y hora de inicio: %s
         Descripción: %s',
                     cliente_record.nombre, cliente_record.apellido, new.id_cliente,
                     new.tipo_tramite, new.f_inicio_gestion, new.descripcion
                 );
         
             -- Si es un update: cierre de trámite
             elsif tg_op = 'UPDATE' and old.estado = 'iniciado' and new.estado in ('solucionado', 'rechazado') then
                 asunto := 'Skynet - cierre de trámite: ' || new.id_tramite;
                 cuerpo := format(
                     'Cliente: %s %s (ID: %s)
         Tipo de trámite: %s
         Inicio: %s
         Fin: %s
         Descripción: %s
         Estado: %s
         Respuesta: %s',
                     cliente_record.nombre, cliente_record.apellido, new.id_cliente,
                     new.tipo_tramite, new.f_inicio_gestion, new.f_fin_gestion,
                     new.descripcion, new.estado, new.respuesta
                 );
             else
                 return new; -- No se cumple ninguna condición
             end if;
         
             -- Insertar email en estado pendiente
             insert into envio_email (
                 f_generacion, email_cliente, asunto, cuerpo, f_envio, estado
             ) values (
                 current_timestamp, cliente_record.email, asunto, cuerpo, null, 'pendiente'
             );
         
             return new;
         end;
         $$ language plpgsql;
     `)

if err != nil {
		log.Fatal("Error creando SP cerrar_tramite:", err)
		
	}
}


