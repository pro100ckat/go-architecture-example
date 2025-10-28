package main

import (
	"context"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/prometheus/client_golang/prometheus"

	"privezu-seirvice/internal/adapters/http/api/v1/health"
	"privezu-seirvice/internal/adapters/http/api/v1/trip/handler"
	"privezu-seirvice/internal/config"
	postgresFake "privezu-seirvice/internal/infrastructure/db/postgres/fake"
	"privezu-seirvice/internal/usecase/trip"
)

func main() {
	if err := run(); err != nil {
		log.Fatal("Error starting server", err)
	}
}

func run() error {
	// if we want to launch our application with default arguments
	cfg := config.NewDefaultConfig()

	// just for example here how u can use another config
	_ = config.NewConfigWithParams(config.ParamsForProgramComponents{
		ENV:  "TEST",
		Port: ":8080",
	})

	tripRepoAdapter := postgresFake.NewFakeTrip() // слой Adapter

	// tripOfferCreateUsecase := tripoffer.NewCreateUseCase(tripRepoAdapter) // слой Application
	// tripOfferListUsecase := tripoffer.NewListUseCase(tripRepoAdapter)

	tripCreateUseCase := trip.NewCreateUseCase(tripRepoAdapter)
	tripListUseCase := trip.NewListUseCase(tripRepoAdapter)

	// --- Метрики ---
	var http2Errors = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "http2_errors_total",
			Help: "Count of HTTP/2 errors by type",
		},
		[]string{"type"},
	)
	prometheus.MustRegister(http2Errors)

	// --- Логгер для ошибок сервера ---
	errorLogger := log.New(log.Writer(), "http-server: ", log.LstdFlags|log.Lshortfile)

	createHandler := handler.NewCreateHandler(tripCreateUseCase)
	listHandler := handler.NewListHandler(tripListUseCase)

	mux := http.NewServeMux()
	mux.HandleFunc("/trip", createHandler.InitHandleFunc())
	mux.HandleFunc("/health", health.InitHandleFunc())
	mux.HandleFunc("/trips", listHandler.InitHandleFunc())

	server := http.Server{
		Handler: mux,

		// Защита от slowloris: клиент должен прислать заголовки быстро
		ReadHeaderTimeout: 2 * time.Second,

		// Весь запрос (заголовки + тело) должен уложиться во время
		ReadTimeout: 10 * time.Second, // API обычно быстрые

		// Время на отправку ответа клиенту
		WriteTimeout: 15 * time.Second, // если нет долгих стримов

		// Держим keep-alive соединение, но не слишком долго
		IdleTimeout: 90 * time.Second, // чаще балансируют на 30–90s

		// Максимальный размер заголовков (обычно хватает 64KB)
		MaxHeaderBytes: 64 * 1024, // 64KB

		Addr: cfg.Port,

		// Если DisableGeneralOptionsHandler = true, Go не обрабатывает OPTIONS.
		//  Тогда нужно самому писать обработчик или middleware,
		//   иначе клиенты будут получать 404
		DisableGeneralOptionsHandler: false,
		TLSNextProto:                 nil,
		ErrorLog:                     errorLogger,
		// HTTP2:                        http2Config,

		// --- Контекст на уровне соединения ---
		BaseContext: func(l net.Listener) context.Context {
			// Можно хранить глобальный ID сервера для логов/трейсов
			// ctx := context.WithValue(context.Background(), "serverID", "api-node-1")
			return context.Background()
		},

		// --- Контекст на уровне соединения (каждого TCP-соединения) ---
		ConnContext: func(ctx context.Context, c net.Conn) context.Context {
			// Можно добавить клиентский IP для метрик/логов
			return context.WithValue(ctx, "clientIP", c.RemoteAddr().String())
		},

		// --- Состояние соединений (ConnState callback) ---
		ConnState: func(c net.Conn, cs http.ConnState) {
			switch cs {
			case http.StateNew:
				log.Printf("New connection from %s", c.RemoteAddr())
			case http.StateActive:
				// соединение активно
			case http.StateIdle:
				// соединение простаивает
			case http.StateHijacked:
				log.Printf("Hijacked connection: %s", c.RemoteAddr())
			case http.StateClosed:
				// соединение закрыто
			}
		},
	}

	sigChan := make(chan os.Signal, 1)
	doneChan := make(chan struct{})
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	// Запуск сервера в отдельной горутине
	go func() {
		log.Printf("Server starting on %s", cfg.Port)
		if err := server.ListenAndServe(); err != nil {
			log.Printf("Server error: %v", err)
			// уведомляем основной поток о необходимости завершения
			close(doneChan)
		}
	}()

	// --- Ожидание события завершения ---
	select {
	case <-doneChan:
		log.Println("Shutdown triggered by server error")
	case sig := <-sigChan:
		log.Printf("Shutdown triggered by signal: %v", sig)
	}

	// Graceful shutdown с таймаутом 15 секунд
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Fatalf("Server Shutdown Failed:%+v", err)
	}

	log.Println("Server exited properly")

	return nil
}

var http2Config = &http.HTTP2Config{
	// Сколько одновременно потоков (стримов) может держать один клиент.
	// Дефолт в Go – 250, но для нагруженных API имеет смысл поднять.
	MaxConcurrentStreams: 1024,

	// Размеры HPACK-таблиц (заголовки HTTP/2 сильно сжимаются).
	// Слишком большие значения дают нагрузку на память, а слишком маленькие — на CPU.
	MaxDecoderHeaderTableSize: 64 * 1024, // 64 KB
	MaxEncoderHeaderTableSize: 64 * 1024, // 64 KB

	// Максимальный размер одного фрейма. Дефолт — 16 KB.
	// Увеличиваем, чтобы сократить накладные расходы на разбиение.
	MaxReadFrameSize: 1 * 1024 * 1024, // 1 MB

	// Flow control — лимиты буфера (per-connection и per-stream).
	// Дефолт в Go ~65KB, что мало для high-throughput.
	MaxReceiveBufferPerConnection: 512 * 1024, // 512 KB
	MaxReceiveBufferPerStream:     256 * 1024, // 256 KB

	// Таймауты — помогают быстро отрубать "подвисших" клиентов.
	SendPingTimeout:  30 * time.Second, // если нет активности — отправим ping
	PingTimeout:      15 * time.Second, // дропнем соединение, если нет ответа
	WriteByteTimeout: 15 * time.Second, // чтобы writer не встал навсегда

	// Безопасность
	PermitProhibitedCipherSuites: false,

	// Метрики (можно привязать к Prometheus или логгеру)
	CountError: func(errType string) {
		// log.Printf("HTTP/2 error: %s", errType)
	},
}
