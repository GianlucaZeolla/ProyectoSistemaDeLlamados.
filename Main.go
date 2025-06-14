package Main

import (
    "database/sql"
    "fmt"
    _ "github.com/lib/pq"
    "log"
)

type clientes struct {
    id_cliente  int
    nombre, apellido string
    dni int
    fecha_nacimiento date
    telefono char(12)
    email text
  
}

func main() {
    createDatabase()

    db, err := sql.Open("postgres", "user=lucifer host=localhost dbname=guarani sslmode=disable")
    if err != nil {
        log.Fatal(err)
    }
    defer db.Close()

    _, err = db.Exec(`create table clientes (id_cliente int, nombre text, apellido text, dni int, fecha_nacimiento date, telefono int, email text)`)
    if err != nil {
        log.Fatal(err)
    }

    _, err = db.Exec(`INSERT INTO clientes (id_cliente, nombre, apellido, dni, fecha_nacimiento, telefono, email) VALUES (1, 'Ken', 'Thompson', 5153057, '1995-05-05', '15-2889-7948', 'ken@thompson.org');
                      INSERT INTO clientes (id_cliente, nombre, apellido, dni, fecha_nacimiento, telefono, email) VALUES (2, 'Dennis', 'Ritchie', 25610126, '1955-04-11', '15-7811-5045', 'dennis@ritchie.org');
                      INSERT INTO clientes (id_cliente, nombre, apellido, dni, fecha_nacimiento, telefono, email) VALUES (3, 'Donald', 'Knuth', 9168297, '1984-04-05', '15-2780-6005', 'don@knuth.org');
                      INSERT INTO clientes (id_cliente, nombre, apellido, dni, fecha_nacimiento, telefono, email) VALUES (4, 'Rob', 'Pike', 4915593, '1946-08-16', '15-1114-9719', 'rob@pike.org');
                      INSERT INTO clientes (id_cliente, nombre, apellido, dni, fecha_nacimiento, telefono, email) VALUES (5, 'Douglas', 'McIlroy', 33187055, '1939-06-09', '15-9625-0245', 'douglas@mcilroy.org');
                      INSERT INTO clientes (id_cliente, nombre, apellido, dni, fecha_nacimiento, telefono, email) VALUES (6, 'Brian', 'Kernighan', 13897948, '1992-11-22', '15-6410-6066', 'brian@kernighan.org');
                      INSERT INTO clientes (id_cliente, nombre, apellido, dni, fecha_nacimiento, telefono, email) VALUES (7, 'Bill', 'Joy', 34115045, '1954-02-04', '15-4215-8655', 'bill@joy.org');
                      INSERT INTO clientes (id_cliente, nombre, apellido, dni, fecha_nacimiento, telefono, email) VALUES (8, 'Marshall Kirk', 'McKusick', 9806005, '1995-12-27', '15-5197-4379', 'marshall_kirk@mckusick.org');
                      INSERT INTO clientes (id_cliente, nombre, apellido, dni, fecha_nacimiento, telefono, email) VALUES (9, 'Theo', 'de Raadt', 5149719, '1950-02-07', '15-6470-9444', 'theo@deraadt.org');
                      INSERT INTO clientes (id_cliente, nombre, apellido, dni, fecha_nacimiento, telefono, email) VALUES (10, 'Cristina', 'Kirchner', 6250245, '1990-08-17', '15-5291-0113', 'cfk@fpv.gov.ar');
                      INSERT INTO clientes (id_cliente, nombre, apellido, dni, fecha_nacimiento, telefono, email) VALUES (11, 'Diego', 'Maradona', 19158655, '1985-02-27', '15-3361-4854', 'diego@dios.com.ar');
                      INSERT INTO clientes (id_cliente, nombre, apellido, dni, fecha_nacimiento, telefono, email) VALUES (12, 'Martín', 'Palermo', 5974379, '1918-06-09', '15-9877-3169', 'martin@palermo.com.ar');
                      INSERT INTO clientes (id_cliente, nombre, apellido, dni, fecha_nacimiento, telefono, email) VALUES (13, 'Guillermo', 'Barros Schelotto', 3910113, '1982-05-03', '15-5020-5695', 'guille@melli.com.ar');
                      INSERT INTO clientes (id_cliente, nombre, apellido, dni, fecha_nacimiento, telefono, email) VALUES (14, 'Susú', 'Pecoraro', 7547862, '1935-04-03', '15-6695-9505', 'susu@pecoraro.com.ar');
                      INSERT INTO clientes (id_cliente, nombre, apellido, dni, fecha_nacimiento, telefono, email) VALUES (15, 'Norma', 'Aleandro', 26614854, '1992-03-18', '15-9155-4115', 'norma@aleandro.com.ar');
                      INSERT INTO clientes (id_cliente, nombre, apellido, dni, fecha_nacimiento, telefono, email) VALUES (16, 'Soledad', 'Silveyra', 7773169, '1957-07-28', '15-9184-4522', 'sole@silveyra.com.ar');
                      INSERT INTO clientes (id_cliente, nombre, apellido, dni, fecha_nacimiento, telefono, email) VALUES (17, 'Libertad', 'Lamarque', 32205695, '1971-03-07', '15-6363-9690', 'libertad@lamarque.com.ar');
                      INSERT INTO clientes (id_cliente, nombre, apellido, dni, fecha_nacimiento, telefono, email) VALUES (18, 'Ana María', 'Picchio', 19020903, '1946-08-06', '15-4819-2117', 'ana.maria@picchio.com.ar');
                      INSERT INTO clientes (id_cliente, nombre, apellido, dni, fecha_nacimiento, telefono, email) VALUES (19, 'Niní', 'Marshall', 10535508, '1951-09-07', '15-9799-6045', 'nini@marshall.com');
                      INSERT INTO clientes (id_cliente, nombre, apellido, dni, fecha_nacimiento, telefono, email) VALUES (20, 'Claudia', 'Lapacó', 30934609, '1961-08-03', '15-2005-4879', 'claudia@lapaco.com.ar'); ;`)

    if err != nil {
        log.Fatal(err)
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
                   
