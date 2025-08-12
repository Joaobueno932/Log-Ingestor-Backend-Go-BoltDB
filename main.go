package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"go.etcd.io/bbolt"
)

var db *bbolt.DB

func ingest(w http.ResponseWriter, r *http.Request) {
	var obj map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&obj); err != nil {
		http.Error(w, "json inválido", http.StatusBadRequest)
		return
	}
	ts := time.Now().Format(time.RFC3339Nano)
	b, _ := json.Marshal(obj)

	db.Update(func(tx *bbolt.Tx) error {
		bucket, _ := tx.CreateBucketIfNotExists([]byte("logs"))
		return bucket.Put([]byte(ts), b)
	})
	fmt.Fprintln(w, "ok")
}

func list(w http.ResponseWriter, r *http.Request) {
	var items []json.RawMessage
	db.View(func(tx *bbolt.Tx) error {
		b := tx.Bucket([]byte("logs"))
		if b == nil { return nil }
		b.ForEach(func(k, v []byte) error {
			items = append(items, json.RawMessage(v))
			return nil
		})
		return nil
	})
	w.Header().Set("content-type","application/json")
	json.NewEncoder(w).Encode(items)
}

func main() {
	var err error
	db, err = bbolt.Open("logs.db", 0600, nil)
	if err != nil { log.Fatal(err) }
	defer db.Close()

	http.HandleFunc("/ingest", ingest)
	http.HandleFunc("/logs", list)
	log.Println("Log ingestor em :8082 -> POST /ingest, GET /logs")
	log.Fatal(http.ListenAndServe(":8082", nil))
}
