
// Archivo: boltdb_skynet.go
package main

import (
	"encoding/json"
	"fmt"
	"log"
	"strconv"

	bolt "go.etcd.io/bbolt"
)

type Cliente struct {
	ID       int    `json:"id_cliente"`
	Nombre   string `json:"nombre"`
	Apellido string `json:"apellido"`
	DNI      int    `json:"dni"`
	Email    string `json:"email"`
}

type Operadore struct {
	ID         int    `json:"id_operadore"`
	Nombre     string `json:"nombre"`
	Apellido   string `json:"apellido"`
	Disponible bool   `json:"disponible"`
}

type Llamado struct {
	ID             int    `json:"id_cola_atencion"`
	IDCliente      int    `json:"id_cliente"`
	Estado         string `json:"estado"`
	IDOperadore    *int   `json:"id_operadore,omitempty"`
	FechaInicio    string `json:"f_inicio_llamado"`
	FechaInicioAtn string `json:"f_inicio_atencion,omitempty"`
	FechaFinAtn    string `json:"f_fin_atencion,omitempty"`
}

type Tramite struct {
	ID             int    `json:"id_tramite"`
	IDCliente      int    `json:"id_cliente"`
	IDColaAtencion int    `json:"id_cola_atencion"`
	Tipo           string `json:"tipo_tramite"`
	Descripcion    string `json:"descripcion"`
	Estado         string `json:"estado"`
	FechaInicio    string `json:"f_inicio_gestion"`
	FechaFin       string `json:"f_fin_gestion,omitempty"`
	Respuesta      string `json:"respuesta,omitempty"`
}

func main() {
	db, err := bolt.Open("skynet_nosql.db", 0600, nil)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	db.Update(func(tx *bolt.Tx) error {
		buckets := []string{"clientes", "operadores", "llamados", "tramites"}
		for _, name := range buckets {
			tx.CreateBucketIfNotExists([]byte(name))
		}
		return nil
	})

	clientes := []Cliente{
		{1, "Ken", "Thompson", 5153057, "ken@thompson.org"},
		{2, "Dennis", "Ritchie", 25610126, "dennis@ritchie.org"},
		{3, "Donald", "Knuth", 9168297, "don@knuth.org"},
	}

	opers := []Operadore{
		{1, "Wilhelm", "Steinitz", true},
		{2, "Emanuel", "Lasker", false},
		{3, "Jose", "Capablanca", true},
	}

	llamados := []Llamado{
		{1, 1, "en espera", nil, "2024-06-20 10:00", "", ""},
		{2, 2, "en linea", intPtr(2), "2024-06-20 09:50", "2024-06-20 09:55", ""},
		{3, 3, "finalizado", intPtr(1), "2024-06-19 14:00", "2024-06-19 14:05", "2024-06-19 14:25"},
	}

	tramites := []Tramite{
		{1, 1, 1, "consulta", "Cambio de plan", "iniciado", "2024-06-20 10:10", "", ""},
		{2, 2, 2, "reclamo", "Corte de servicio", "solucionado", "2024-06-20 09:56", "2024-06-20 10:12", "Reestablecido"},
		{3, 3, 3, "consulta", "Facturación", "rechazado", "2024-06-19 14:10", "2024-06-19 14:30", "No corresponde"},
	}

	escribirTodos(db, "clientes", clientes)
	escribirTodos(db, "operadores", opers)
	escribirTodos(db, "llamados", llamados)
	escribirTodos(db, "tramites", tramites)

	leerBucket(db, "clientes")
	leerBucket(db, "operadores")
	leerBucket(db, "llamados")
	leerBucket(db, "tramites")
}

func escribirTodos[T any](db *bolt.DB, bucket string, datos []T) {
	for i, d := range datos {
		data, err := json.Marshal(d)
		if err != nil {
			log.Fatal(err)
		}
		key := strconv.Itoa(i + 1)
		db.Update(func(tx *bolt.Tx) error {
			b := tx.Bucket([]byte(bucket))
			return b.Put([]byte(key), data)
		})
	}
}

func leerBucket(db *bolt.DB, bucket string) {
	fmt.Printf("\n=== %s ===\n", bucket)
	db.View(func(tx *bolt.Tx) error {
		b := tx.Bucket([]byte(bucket))
		return b.ForEach(func(k, v []byte) error {
			fmt.Printf("%s: %s\n", k, v)
			return nil
		})
	})
}

func intPtr(i int) *int { return &i }
