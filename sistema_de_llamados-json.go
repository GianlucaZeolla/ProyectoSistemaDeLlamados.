

package main

import (
	"encoding/json"
	"fmt"
	"log"
	"strconv"

	bolt "go.etcd.io/bbolt"
)

type Cliente struct {
	ID       int    json:"id_cliente"
	Nombre   string json:"nombre"
	Apellido string json:"apellido"
	Email    string json:"email"
	Telefono string json:"telefono"
}

type Operadore struct {
	ID         int    json:"id_operadore"
	Nombre     string json:"nombre"
	Apellido   string json:"apellido"
	Disponible bool   json:"disponible"
}

type Llamado struct {
	ID              int    json:"id_cola_atencion"
	IDCliente       int    json:"id_cliente"
	IDOperadore     int    json:"id_operadore"
	FInicioLlamado  string json:"f_inicio_llamado"
	FInicioAtencion string json:"f_inicio_atencion"
	FFinAtencion    string json:"f_fin_atencion"
	Estado          string json:"estado"
}

type Tramite struct {
	ID              int    json:"id_tramite"
	IDCliente       int    json:"id_cliente"
	IDColaAtencion  int    json:"id_cola_atencion"
	Tipo            string json:"tipo_tramite"
	Descripcion     string json:"descripcion"
	FInicioGestion  string json:"f_inicio_gestion"
	FFinGestion     string json:"f_fin_gestion"
	Respuesta       string json:"respuesta"
	Estado          string json:"estado"
}

func createUpdate(db *bolt.DB, bucketName string, key []byte, val []byte) error {
	tx, err := db.Begin(true)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	b, _ := tx.CreateBucketIfNotExists([]byte(bucketName))
	err = b.Put(key, val)
	if err != nil {
		return err
	}

	return tx.Commit()
}

func readUnique(db *bolt.DB, bucketName string, key []byte) ([]byte, error) {
	var buf []byte
	err := db.View(func(tx *bolt.Tx) error {
		b := tx.Bucket([]byte(bucketName))
		if b != nil {
			buf = b.Get(key)
		}
		return nil
	})

	return buf, err
}

func main() {
	db, err := bolt.Open("sistema_llamados.db", 0600, nil)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	clientes := []Cliente{
		{1, "Ken", "Thompson", "ken@thompson.org", "15-2889-7948"},
		{2, "Dennis", "Ritchie", "dennis@ritchie.org", "15-7811-5045"},
		{3, "Rob", "Pike", "rob@pike.org", "15-1114-9719"},
	}

	operadores := []Operadore{
		{1, "Wilhelm", "Steinitz", true},
		{2, "Emanuel", "Lasker", true},
		{3, "Jose Raul", "Capablanca", false},
	}

	llamados := []Llamado{
		{1, 1, 1, "2025-06-20 10:00:00", "2025-06-20 10:05:00", "2025-06-20 10:20:00", "finalizado"},
		{2, 2, 2, "2025-06-21 11:00:00", "", "", "en espera"},
		{3, 3, 3, "2025-06-22 09:30:00", "2025-06-22 09:35:00", "", "en linea"},
	}

	tramites := []Tramite{
		{1, 1, 1, "consulta", "Consulta sobre cambio de plan", "2025-06-20 10:21:00", "2025-06-20 10:30:00", "Cambio efectuado", "solucionado"},
		{2, 2, 2, "reclamo", "Corte de servicio", "2025-06-21 11:05:00", "2025-06-21 11:40:00", "Error técnico resuelto", "solucionado"},
		{3, 3, 3, "consulta", "Duda sobre factura", "2025-06-22 09:40:00", "2025-06-22 09:50:00", "Se explicó el detalle", "solucionado"},
	}

	for _, c := range clientes {
		data, _ := json.Marshal(c)
		createUpdate(db, "clientes", []byte(strconv.Itoa(c.ID)), data)
	}
	fmt.Println("Clientes guardados")

	for _, o := range operadores {
		data, _ := json.Marshal(o)
		createUpdate(db, "operadores", []byte(strconv.Itoa(o.ID)), data)
	}
	fmt.Println("Operadores guardados")

	for _, l := range llamados {
		data, _ := json.Marshal(l)
		createUpdate(db, "llamados", []byte(strconv.Itoa(l.ID)), data)
	}
	fmt.Println("Llamados guardados")

	for _, t := range tramites {
		data, _ := json.Marshal(t)
		createUpdate(db, "tramites", []byte(strconv.Itoa(t.ID)), data)
	}
	fmt.Println("Trámites guardados")

	
	fmt.Println("\n== Lectura de Clientes ==")
	for _, c := range clientes {
		res, _ := readUnique(db, "clientes", []byte(strconv.Itoa(c.ID)))
		fmt.Println(string(res))
	}

	fmt.Println("\n== Lectura de Operadores ==")
	for _, o := range operadores {
		res, _ := readUnique(db, "operadores", []byte(strconv.Itoa(o.ID)))
		fmt.Println(string(res))
	}

	fmt.Println("\n== Lectura de Llamados ==")
	for _, l := range llamados {
		res, _ := readUnique(db, "llamados", []byte(strconv.Itoa(l.ID)))
		fmt.Println(string(res))
	}

	fmt.Println("\n== Lectura de Trámites ==")
	for _, t := range tramites {
		res, _ := readUnique(db, "tramites", []byte(strconv.Itoa(t.ID)))
		fmt.Println(string(res))
	}
}
