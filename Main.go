package Main

import (
    "database/sql"
    "fmt"
    _ "github.com/lib/pq"
    "log"
)



func main() {

         var opcion int

         for opcion != 10 {
         	fmt.Println("Elegi una opcion: ")
         	fmt.Println("1. Crear BD")
         	fmt.Println("2. Crear Tablas")
         	fmt.Println("3. Agregar PKs y FKs")
         	fmt.Println("4. Eliminar PKs y FKs")
         	fmt.Println("5. Cargar datos")
         	fmt.Println("6. Crear sp y trigger")
         	fmt.Println("7. Ingresar llamado")
         	fmt.Println("8. Desistimiento de llamado")
         	fmt.Println("9. Atencion llamado en espera")
         	fmt.Println("10. Alta de tramite")
         	fmt.Println("11. Finalizacion de llamdo")
         	fmt.Println("12. Cierre de tramite")
         	fmt.Println("13. Reporte de rendimiento operadore")
         	fmt.Println("14. Envio de emails a clientes")
         	fmt.Println("15. salir")
         	fmt.Println("Ingrese una opcion: ")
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
         		     cargarDatos()
         	    case opcion == 5:
         	         crearSP()
         	         crearTriggers()
         	    case opcion == 6:
         	    case opcion == 7:
         	    case opcion == 8:
         	    case opcion == 9:
         	    case opcion == 10:
         	    case opcion == 11:
         	    case opcion == 12:
         	    case opcion == 13:
         	    case opcion == 14:
         	    case opcion == 15:
         	         fmt.Println("Adios!")
         	         
         	    default:
         	         fmt.Println("La opcion ingresada no es valida, por favor ingrese otro numero")
         	    
         		   
         	}



         
         }

         




func crearDB() {

    db, err := sql.Open("postgres", "user=lucifer host=localhost dbname=guarani sslmode=disable")
    if err != nil {
        log.Fatal(err)
    }
    defer db.Close()



func createTables() {

    _, err = db.Exec(`create table clientes (id_cliente int, nombre text, apellido text, dni int, fecha_nacimiento date, telefono int, email text);
    create table operadore (id_operadore int, nombre text, apellido text, dni int, fecha_ingreso date, disponible boolean);
    create table cola_atencion (id_cola_atencion int, id_cliente int, f_inicio_llamado timestamp, id_operadore int, f_inicio_atencion timestamp, f_fin_atencion timestamp, estado char(15));
    create table tramite (id_tramite int, id_cliente int, id_cola_atencion int, tipo_tramite char(10), f_inicio_gestion timestamp, descripcion text, f_fin_gestion timestamp, respuesta text, estado char(15));
    create table rendimiento_operadore (id_operadore int, fecha_atencion date, duracion_total_atenciones interval, cantidad_total_atenciones int, duracion_promedio_total_atenciones interval, duracion_atenciones_finalizadas interval, cantidad_atenciones_finalizadas int, duracion_promedio_atenciones_finalizadas interval, duracion_atenciones_desistidas interval, cantidad_atenciones_desistidas int, duracion_promedio_atenciones_desistidas interval);
    create table error (id_error int, operacion char(15), id_cliente int, id_cola_atencion int, tipo_tramite char(10), id_tramite int, estado_cierre_tramite char(15), f_error timestamp, motivo varchar(80));
    create table envio_email (id_email int, f_generacion timestamp, email_cliente text, asunto text, cuerpo text, f_envio timestamp, estado char(10));
    `)
    
    if err != nil {
        log.Fatal(err)
    }
    defer db.Close()

    fmt.Println("Tablas creadas exitosamente.")


func crearPK() {

func crearPK() {
    db, err := sql.Open("postgres", "user=lucifer host=localhost dbname=deantueno_fernandez_saibur_zeolla_db2 sslmode=disable")
    if err != nil {
        log.Fatal(err)
    }
    defer db.Close()

    
    _, err = db.Exec(`
        ALTER TABLE operadore ADD PRIMARY KEY (id_operadore);
        -- si alguna tabla no tiene PK definida en la creación, agregala acá
    `)
    if err != nil {
        log.Fatal(err)
    }

    fmt.Println("Claves primarias agregadas correctamente.")
}


}


func crearFK() {
	db, err := sql.Open("postgres", "user=lucifer host=localhost dbname=deantueno_fernandez_saibur_zeolla_db2 sslmode=disable")
    if err != nil {
        log.Fatal(err)
    }
    defer db.Close()

    _, err = db.Exec(`
        ALTER TABLE cola_atencion
            ADD CONSTRAINT fk_cliente FOREIGN KEY (id_cliente) REFERENCES cliente(id_cliente),
            ADD CONSTRAINT fk_operadore FOREIGN KEY (id_operadore) REFERENCES operadore(id_operadore);

        ALTER TABLE tramite
            ADD CONSTRAINT fk_cliente_tramite FOREIGN KEY (id_cliente) REFERENCES cliente(id_cliente),
            ADD CONSTRAINT fk_cola_atencion FOREIGN KEY (id_cola_atencion) REFERENCES cola_atencion(id_cola_atencion);
    `)
    if err != nil {
        log.Fatal(err)
    }

    fmt.Println("Claves foráneas agregadas correctamente.")
}

}

func eliminarPKsYFKs() {
    db, err := sql.Open("postgres", "user=lucifer host=localhost dbname=deantueno_fernandez_saibur_zeolla_db2 sslmode=disable")
    if err != nil {
        log.Fatal(err)
    }
    defer db.Close()

    _, err = db.Exec(`
        ALTER TABLE cola_atencion
            DROP CONSTRAINT IF EXISTS fk_cliente,
            DROP CONSTRAINT IF EXISTS fk_operadore;

        ALTER TABLE tramite
            DROP CONSTRAINT IF EXISTS fk_cliente_tramite,
            DROP CONSTRAINT IF EXISTS fk_cola_atencion;

        ALTER TABLE operadore DROP CONSTRAINT IF EXISTS operadore_pkey;
        -- eliminá las PKs según los nombres que tenga tu base, o usá DROP CONSTRAINT con el nombre correcto
    `)
    if err != nil {
        log.Fatal(err)
    }

    fmt.Println("Claves primarias y foráneas eliminadas correctamente.")
}




func cargarDatos() {

    _, err = db.Exec(`insert into clientes (id_cliente, nombre, apellido, dni, fecha_nacimiento, telefono, email) values (1, 'ken', 'thompson', 5153057, '1995-05-05', '15-2889-7948', 'ken@thompson.org');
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

                      insert into operadores (id_operadore, nombre, apellido, dni, fecha_ingreso, disponible) values (1, 'wilhelm', 'steinitz', 5053058, '2018-05-14', true);
                      insert into operadores (id_operadore, nombre, apellido, dni, fecha_ingreso, disponible) values (2, 'emanuel', 'lasker', 24610127, '2018-12-24', true);
                      insert into operadores (id_operadore, nombre, apellido, dni, fecha_ingreso, disponible) values (3, 'jose raul', 'capablanca', 9068298, '2019-11-19', true);
                      

                      `)

    if err != nil {
        log.Fatal(err)
    }
    fmt.Println("Tablas cargadas")

}
    
    rows, err := db.Query(`select * from clientes`)
        if err != nil {
            log.Fatal(err)
        }
        defer rows.Close()
        var c clientes
        for rows.Next() {
            if err := rows.Scan(&c.nombre, &c.apellido, &c.dni, &c.fecha_nacimiento, &c.telefono,&c.email); err != nil {
                log.Fatal(err)
            }
            fmt.Printf("%v %v %v\n", c.nombre, c.apellido, c.dni, c.fecha_nacimiento, c.telefono,c.email)
        }
        if err = rows.Err(); err != nil {
            log.Fatal(err)
        }
                   
