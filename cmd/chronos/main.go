package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"

	core_logger "github.com/Planshger/chronos-backend/internal/core/logger"
	core_postgres_pool "github.com/Planshger/chronos-backend/internal/core/repository/postgres/pool"
	core_http_middleware "github.com/Planshger/chronos-backend/internal/core/transport/http/middleware"
	core_http_server "github.com/Planshger/chronos-backend/internal/core/transport/http/server"
	auth_postgres_repository "github.com/Planshger/chronos-backend/internal/features/auth/repository/postgres"
	auth_service "github.com/Planshger/chronos-backend/internal/features/auth/service"
	auth_transport_http "github.com/Planshger/chronos-backend/internal/features/auth/transport/http"
	chat_postgres_repository "github.com/Planshger/chronos-backend/internal/features/chat/repository/postgres"
	chat_service "github.com/Planshger/chronos-backend/internal/features/chat/service"
	chat_transport_http "github.com/Planshger/chronos-backend/internal/features/chat/transport/http"
	plans_postgres_repository "github.com/Planshger/chronos-backend/internal/features/plans/repository/postgres"
	plans_service "github.com/Planshger/chronos-backend/internal/features/plans/service"
	plans_transport_http "github.com/Planshger/chronos-backend/internal/features/plans/transport/http"
	statistics_postgres_repository "github.com/Planshger/chronos-backend/internal/features/statistics/repository/postgres"
	statistics_service "github.com/Planshger/chronos-backend/internal/features/statistics/service"
	statistics_transport_http "github.com/Planshger/chronos-backend/internal/features/statistics/transport/http"
	tasks_postgres_repository "github.com/Planshger/chronos-backend/internal/features/tasks/repository/postgres"
	tasks_service "github.com/Planshger/chronos-backend/internal/features/tasks/service"
	tasks_transport_http "github.com/Planshger/chronos-backend/internal/features/tasks/transport/http"
	users_postgres_repository "github.com/Planshger/chronos-backend/internal/features/users/repository/postgres"
	users_services "github.com/Planshger/chronos-backend/internal/features/users/service"
	users_transport_http "github.com/Planshger/chronos-backend/internal/features/users/transport/http"
	"go.uber.org/zap"
)

func main() {
	ctx, cancel := signal.NotifyContext(
		context.Background(),
		syscall.SIGINT, syscall.SIGTERM,
	)
	defer cancel()

	logger, err := core_logger.NewLogger(core_logger.NewConfigMust())

	if err != nil {
		fmt.Println("failed to init application logger:", err)
		os.Exit(1)
	}
	defer logger.Close()

	logger.Debug("initializing postgres connection pool")
	pool, err := core_postgres_pool.NewConnectionPool(
		ctx,
		core_postgres_pool.NewConfigMust(),
	)

	if err != nil {
		logger.Fatal("failed to init postgres connection pool", zap.Error(err))
	}
	defer pool.Close()

	logger.Debug("initializing features", zap.String("feature", "users"))
	usersRepository := users_postgres_repository.NewUsersRepository(pool)
	usersService := users_services.NewUsersService(usersRepository)
	usersTransportHTTP := users_transport_http.NewUsersHTTPHandler(usersService)

	logger.Debug("initializing features", zap.String("feature", "auth"))
	authRepository := auth_postgres_repository.NewAuthRepository(pool)
	authService := auth_service.NewAuthService(
		usersService,
		authRepository,
		auth_service.NewConfigMust(),
	)
	authTransportHTTP := auth_transport_http.NewAuthHTTPHandler(authService)

	logger.Debug("initializing features", zap.String("feature", "plans"))
	plansRepository := plans_postgres_repository.NewPlansRepository(pool)
	plansService := plans_service.NewPlansService(plansRepository)
	plansTransportHTTP := plans_transport_http.NewPlansHTTPHandler(plansService)

	logger.Debug("initializing features", zap.String("feature", "tasks"))
	tasksRepository := tasks_postgres_repository.NewTasksRepository(pool)
	tasksService := tasks_service.NewTasksService(tasksRepository)
	tasksTransportHTTP := tasks_transport_http.NewTasksHTTPHandler(tasksService)

	logger.Debug("initializing features", zap.String("feature", "statistics"))
	statisticsRepository := statistics_postgres_repository.NewStatisticsRepository(pool)
	statisticsService := statistics_service.NewStatisticsService(statisticsRepository)
	statisticsTransportHTTP := statistics_transport_http.NewStatisticsHTTPHandler(statisticsService)

	logger.Debug("initializing features", zap.String("feature", "chat"))
	chatConfig := chat_service.NewConfigMust()
	chatRepository := chat_postgres_repository.NewChatRepository(pool)
	chatService := chat_service.NewChatService(chatRepository, chatConfig)
	chatTransportHTTP := chat_transport_http.NewChatHTTPHandler(chatService, chatConfig.InternalToken)

	logger.Debug("initializing HTTP server")
	httpConfig := core_http_server.NewConfigMust()
	httpServer := core_http_server.NewHTTPServer(
		httpConfig,
		logger,
		core_http_middleware.RequestID(),
		core_http_middleware.Logger(logger),
		core_http_middleware.Panic(),
		core_http_middleware.Trace(),
		core_http_middleware.CORS(httpConfig.AllowedOrigins...),
	)
	apiVersionRouter := core_http_server.NewAPIVersionRouter(core_http_server.ApiVersion1)
	apiVersionRouter.RegisterRoutes(authTransportHTTP.Routes()...)
	for _, route := range usersTransportHTTP.Routes() {
		switch {
		case route.Path == "/users" &&
			(route.Method == http.MethodPost || route.Method == http.MethodGet):
			route.Handler = authTransportHTTP.RequireAdmin(route.Handler)

		case route.Path == "/users/{id}" && route.Method == http.MethodGet:
			route.Handler = authTransportHTTP.RequireOwnerOrAdmin(route.Handler)

		case route.Path == "/users/{id}" && route.Method == http.MethodPatch:
			route.Handler = authTransportHTTP.RequireOwnerOrAdmin(route.Handler)

		case route.Path == "/users/{id}" && route.Method == http.MethodDelete:
			route.Handler = authTransportHTTP.RequireAdmin(route.Handler)
		}

		apiVersionRouter.RegisterRoutes(route)
	}
	for _, route := range plansTransportHTTP.Routes() {
		switch {
		case route.Path == "/plans" && route.Method == http.MethodPost:
			route.Handler = authTransportHTTP.RequireAdmin(route.Handler)

		case route.Path == "/plans/{id}" &&
			(route.Method == http.MethodPatch || route.Method == http.MethodDelete):
			route.Handler = authTransportHTTP.RequireAdmin(route.Handler)
		}

		apiVersionRouter.RegisterRoutes(route)
	}
	for _, route := range tasksTransportHTTP.Routes() {
		route.Handler = authTransportHTTP.RequireTasksOwnerOrAdmin(route.Handler)
		apiVersionRouter.RegisterRoutes(route)
	}
	for _, route := range statisticsTransportHTTP.Routes() {
		route.Handler = authTransportHTTP.RequireTasksOwnerOrAdmin(route.Handler)
		apiVersionRouter.RegisterRoutes(route)
	}
	for _, route := range chatTransportHTTP.Routes() {
		switch {
		case strings.HasPrefix(route.Path, "/internal/"):
			route.Handler = chatTransportHTTP.AuthenticateInternal(route.Handler)

		case route.Path == "/messages/ws":

		default:
			route.Handler = authTransportHTTP.Authenticate(route.Handler)
		}
		apiVersionRouter.RegisterRoutes(route)
	}
	httpServer.RegisterAPIRouters(apiVersionRouter)

	if err := httpServer.Run(ctx); err != nil {
		logger.Error("HTTP server run error", zap.Error(err))
	}
}
