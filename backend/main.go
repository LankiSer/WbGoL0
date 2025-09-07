package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"os"

	"l0/backend/cache"
	"l0/backend/database"
	"l0/backend/handlers"
	"l0/backend/kaffka"
)

func main() {
	db, err := database.Connect()
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	ctx := context.Background()
	if err := database.EnsureSchema(ctx, db); err != nil {
		log.Fatal(err)
	}

	c := cache.New()
	all, err := database.LoadAllOrdersJSON(ctx, db)
	if err == nil {
		c.BulkSet(all)
	}

	mux := http.NewServeMux()
	mux.Handle("/order/", handlers.GetOrderHandler(c))
	mux.Handle("/", http.FileServer(http.Dir("backend/static")))

	if seed := os.Getenv("SEED_ORDER_JSON"); seed != "" {
		b := []byte(seed)
		var m map[string]any
		if json.Unmarshal(b, &m) == nil {
			id, _ := m["order_uid"].(string)
			if id != "" {
				_ = database.SaveOrderJSON(ctx, db, id, b)
				c.Set(id, b)
			}
		}
	}

	addr := ":8081"
	log.Println("http on", addr)
	go func() { log.Fatal(http.ListenAndServe(addr, mux)) }()

	brokers := os.Getenv("KAFKA_BROKERS")
	topic := os.Getenv("KAFKA_TOPIC")
	group := os.Getenv("KAFKA_GROUP")
	if brokers != "" && topic != "" && group != "" {
		log.Println("kafka consumer on", brokers, topic, group)
		h := func(b []byte) error { return kaffka.ConsumeJSON(ctx, db, b, c.Set) }
		if err := kaffka.RunConsumer(ctx, brokers, topic, group, h); err != nil {
			log.Fatal(err)
		}
	}

	select {}
}
