package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	_ "github.com/go-sql-driver/mysql"
	"github.com/joho/godotenv"
)

var db *sql.DB

func main() {
	// โหลดไฟล์ .env
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	// เชื่อมต่อ MySQL
	dbUser := os.Getenv("DB_USER")
	dbPass := os.Getenv("DB_PASS")
	dbName := os.Getenv("DB_NAME")
	dbHost := os.Getenv("DB_HOST")
	dbPort := os.Getenv("DB_PORT")

	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s", dbUser, dbPass, dbHost, dbPort, dbName)
	db, err = sql.Open("mysql", dsn)
	if err != nil {
		log.Fatal("Cannot connect to database:", err)
	}
	defer db.Close()

	// ทดสอบการเชื่อมต่อ
	err = db.Ping()
	if err != nil {
		log.Fatal("Database not reachable:", err)
	}

	// ตั้งค่า Gin router
	router := gin.Default()

	//  Middleware
	router.Use(gin.Logger())
	router.Use(gin.Recovery())

	router.Use(cors.Default())

	//  api
	router.GET("/users", getAllUsers)
	router.GET("/users/:uid", getUserByID)

	//  รันเซิร์ฟเวอร์
	router.Run(":8080")
}


func getAllUsers(c *gin.Context) {
	rows, err := db.Query("SELECT uid,uname,ugroup FROM igate.app_usrs")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	

	var users []map[string]interface{} // ความหมายเปรียบกับ js เป็น array ที่มีโครงสร้างแบบ obj โดยมีชื่อ เป็น String และ value เป็น type อะไรก็ได้
	for rows.Next() {
		var uid int
		var uname, ugroup string
		rows.Scan(&uid, &uname, &ugroup)
		// fmt.Println(uid,uname,ugroup)
		users = append(users, gin.H{"uid": uid, "uname": uname, "ugroup": ugroup})
	}

	c.JSON(http.StatusOK, users)
}


// rows.Next()	   						for (let row of rows)
// rows.Scan(&id, &name, &email)		const { id, name, email } = row
// users = append(users, ...)  			users.push({...})
// gin.H{} (map[string]interface{})		{} (object)


func getUserByID(c *gin.Context) {
	uid := c.Param("uid")
	var uname, ugroup string
	err := db.QueryRow("SELECT uname,ugroup FROM igate.app_usrs WHERE uid = ?", uid).Scan(&uname, &ugroup)

	if err == sql.ErrNoRows {
		c.JSON(http.StatusNotFound, gin.H{"message": "User not found"})
		return
	} else if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"uid": uid, "uname": uname, "ugroup": ugroup})
}

