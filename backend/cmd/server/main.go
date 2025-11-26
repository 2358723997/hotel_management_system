package main

import (
	"log"

	"hotel-management-system/backend/internal/handler"
	"hotel-management-system/backend/internal/middleware"
	"hotel-management-system/backend/internal/repository"
	"hotel-management-system/backend/internal/service"
	"hotel-management-system/backend/pkg/config"
	"hotel-management-system/backend/pkg/database"

	"github.com/gin-gonic/gin"
)

func main() {
	// 加载配置
	cfg, err := config.LoadConfig("../../configs/config.yaml")
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// 初始化数据库
	db, err := database.NewDatabase(cfg, false) // 使用MySQL
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	// 初始化仓库
	propertyRepo := repository.NewPropertyRepository(db.DB)
	roomTypeRepo := repository.NewRoomTypeRepository(db.DB)
	roomRepo := repository.NewRoomRepository(db.DB)

	// 初始化服务
	propertyService := service.NewPropertyService(propertyRepo)
	roomTypeService := service.NewRoomTypeService(roomTypeRepo)
	roomService := service.NewRoomService(roomRepo)

	// 初始化处理器
	propertyHandler := handler.NewPropertyHandler(propertyService)
	roomTypeHandler := handler.NewRoomTypeHandler(roomTypeService)
	roomHandler := handler.NewRoomHandler(roomService)

	// 创建Gin路由
	router := gin.Default()

	// 中间件
	router.Use(middleware.CORSMiddleware())
	router.Use(middleware.LoggingMiddleware())

	// 健康检查
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status": "OK",
			"message": "Hotel Management System is running",
		})
	})

	// API路由组
	api := router.Group("/api")
	{
		// 房源管理路由
		properties := api.Group("/properties")
		{
			properties.GET("", propertyHandler.GetAllProperties)
			properties.POST("", propertyHandler.CreateProperty)
			properties.GET("/:id", propertyHandler.GetProperty)
			properties.PUT("/:id", propertyHandler.UpdateProperty)
			properties.DELETE("/:id", propertyHandler.DeleteProperty)

			// 房型管理路由
			properties.GET("/:property_id/room-types", roomTypeHandler.GetRoomTypesByProperty)
			roomTypes := api.Group("/room-types")
			{
				roomTypes.POST("", roomTypeHandler.CreateRoomType)
				roomTypes.GET("/:id", roomTypeHandler.GetRoomType)
				roomTypes.PUT("/:id", roomTypeHandler.UpdateRoomType)
				roomTypes.DELETE("/:id", roomTypeHandler.DeleteRoomType)
			}

			// 房间管理路由
			properties.GET("/:property_id/rooms", roomHandler.GetRoomsByProperty)
			rooms := api.Group("/rooms")
			{
				rooms.POST("", roomHandler.CreateRoom)
				rooms.GET("/:id", roomHandler.GetRoom)
				rooms.PUT("/:id", roomHandler.UpdateRoom)
				rooms.PATCH("/:id/status", roomHandler.UpdateRoomStatus)
				rooms.DELETE("/:id", roomHandler.DeleteRoom)
			}
			roomTypes.GET("/:room_type_id/rooms", roomHandler.GetRoomsByRoomType)
		}
	}

	// 启动服务器
	addr := cfg.Server.Host + ":" + cfg.Server.Port
	log.Printf("Server starting on %s", addr)
	if err := router.Run(addr); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}