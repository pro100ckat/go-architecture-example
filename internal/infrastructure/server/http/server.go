package http

import (
	"context"
	"log"
	"net"
	"net/http"
	"time"
)

type Config struct {
	Addr         string // ":8080"
	ReadTimeout  time.Duration
	WriteTimeout time.Duration
	IdleTimeout  time.Duration
}

type Server struct {
	httpServer *http.Server
}

// New принимает уже готовый router (http.Handler),
// навешивает infra-middleware и создаёт http.Server.
func New(cfg Config, baseHandler http.Handler, middlewares ...Middleware) *Server {
	handlerWithMiddleware := Chain(baseHandler, middlewares...)

	return &Server{
		httpServer: &http.Server{
			Handler: handlerWithMiddleware,

			// Защита от slowloris: клиент должен прислать заголовки быстро
			ReadHeaderTimeout: 2 * time.Second,

			// Весь запрос (заголовки + тело) должен уложиться во время
			ReadTimeout: cfg.ReadTimeout, // API обычно быстрые

			// Время на отправку ответа клиенту
			WriteTimeout: cfg.WriteTimeout, // если нет долгих стримов

			// Держим keep-alive соединение, но не слишком долго
			IdleTimeout: cfg.IdleTimeout, // чаще балансируют на 30–90s

			// Максимальный размер заголовков (обычно хватает 64KB)
			MaxHeaderBytes: 64 * 1024, // 64KB

			Addr: cfg.Addr,

			// Если DisableGeneralOptionsHandler = true, Go не обрабатывает OPTIONS.
			//  Тогда нужно самому писать обработчик или middleware,
			//   иначе клиенты будут получать 404
			DisableGeneralOptionsHandler: false,
			TLSNextProto:                 nil,
			// ErrorLog:                     errorLogger,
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
		},
	}
}

// Start запускает сервер и слушает ctx для graceful shutdown.
func (s *Server) Start(ctx context.Context) error {
	// Грейсфул-шатдаун
	go func() {
		<-ctx.Done()

		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		_ = s.httpServer.Shutdown(shutdownCtx)
	}()

	// Основной блокирующий вызов
	err := s.httpServer.ListenAndServe()
	if err == http.ErrServerClosed {
		// нормальное завершение
		return nil
	}

	return err
}
