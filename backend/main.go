package main

import (
	"context"
	"log"
	"net/http"
	"os"

	"l0/backend/cache"
	"l0/backend/database"
	"l0/backend/handlers"
	"l0/backend/kaffka"
)

func main() {
	// Подключаемся к базе данных
	db, err := database.Connect()
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	ctx := context.Background()
	// Обеспечиваем наличие схемы и выполняем сидирование тестового заказа (если таблица пуста)
	if err := database.EnsureSchema(ctx, db); err != nil {
		log.Fatal(err)
	}

	// Инициализируем кэш и загружаем все заказы из БД
	c := cache.New()
	all, err := database.LoadAllOrdersJSON(ctx, db)
	if err == nil {
		c.BulkSet(all)
	}

	// HTTP маршруты: получение заказа и статика
	mux := http.NewServeMux()
	mux.Handle("/order/", handlers.GetOrderHandler(c))
	mux.Handle("/", http.FileServer(http.Dir("backend/static")))

	// Запуск HTTP сервера
	addr := ":8081"
	log.Println("http on", addr)
	go func() { log.Fatal(http.ListenAndServe(addr, mux)) }()

	// Запуск Kafka-консьюмера, если заданы настройки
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
