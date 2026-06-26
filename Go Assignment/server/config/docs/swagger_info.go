package docs

// @title SpotSync Parking Management API
// @version 1.0
// @description Production Ready Parking Reservation API built with Go, Echo, GORM and PostgreSQL.
// @description
// @description Features:
// @description - JWT Authentication
// @description - Role Based Authorization
// @description - Parking Zone Management
// @description - Reservation Management
// @description - Transaction Safe Booking
// @description - Pagination
// @description - Validation
// @description - Swagger Documentation

// @contact.name SpotSync API Support
// @contact.email support@spotsync.com

// @license.name MIT
// @license.url https://opensource.org/licenses/MIT

// @host localhost:8080
// @BasePath /api/v1

// @schemes http https

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Enter JWT token in the format:
//
//	Bearer <your_token>
//
// Example:
//
//	Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...

type SwaggerInfo struct{}
