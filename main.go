package main

import (
	"database/sql"
	"encoding/csv"
	"fmt"
	"log"
	"os"
	"strconv"

	"github.com/go-sql-driver/mysql"
)

type User struct {
	ID     int
	Name   string
	Email  string
	Salary float64
}

func main() {
	file, err := os.Open("users.csv")
	if err != nil {
		fmt.Println("Error while Opening the file")
	}
	defer file.Close()

	reader := csv.NewReader(file)

	records, err := reader.ReadAll()
	if err != nil {
		fmt.Println("Error while reading tthe file")
	}

	var users []User

	for i, row := range records {
		if i == 0 {
			continue
		}
		id, _ := strconv.Atoi(row[0])
		salary, _ := strconv.ParseFloat(row[3], 64)
		user := User{
			ID:     id,
			Name:   row[1],
			Email:  row[2],
			Salary: salary,
		}
		users = append(users, user)

	}
	for _, user := range users {
		fmt.Println(user)
	}
	for _, user := range users {
		if user.Salary > 30000 {
			fmt.Println("User Id", user.ID, "User Name", user.Name)
		}
		fmt.Println(user.Salary)
	}

	//Data Base Connection
	//dsn:="root@localhost:3306"
	// dsn := "root:Divi@721272@tcp(localhost:3306)/chandu"
	// db, err := sql.Open("mysql", dsn)
	cfg := mysql.Config{
		User:                 "root",
		Passwd:               "Divi@721272",
		Net:                  "tcp",
		Addr:                 "localhost:3306",
		DBName:               "chandu",
		AllowNativePasswords: true,
	}

	db, err := sql.Open("mysql", cfg.FormatDSN())
	if err != nil {
		fmt.Println("Error while connecting the data base")
	}
	defer db.Close()

	//Insertion into database
	query := `INSERT INTO users(id,name,email,salary) VALUES(?,?,?,?)`

	stmt, err := db.Prepare(query)
	if err != nil {
		log.Fatal(err)
	}
	defer stmt.Close()
	for _, user := range users {
		_, err := stmt.Exec(
			user.ID,
			user.Name,
			user.Email,
			user.Salary,
		)
		if err != nil {
			log.Fatal(err)
		}
	}
	fmt.Println("Data Inserted Successfully into Mysql DB")

}
