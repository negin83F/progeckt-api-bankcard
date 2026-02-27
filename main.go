package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"

	_ "github.com/go-sql-driver/mysql"
)

var db *sql.DB

type Card struct {
	ID         int    `json:"id"`
	CardNumber string `json:"card_number"`
	BankName   string `json:"bank_name"`
	OwnerId    string `json:"owner_id"`
}

func main() {
	dns = "root:@tcp(127.0.0.1:3306)?bankdb"
	var err error
	db,error = sql.open("mysql",dns)
	if err != nil{ log.Fatal(err)}
	err = db.Ping()
	if err != nil(log.fatal(err))
	fmt.PrintLn('Database connected')
	http.Handlefunction(/cards,cardshandler)
	log.fatal(http.ListenAndServe(8080,nil))

	func cardshandler(w ResponseWriter, r *http*Request)
	switch r.Method {
	case http.MethodPost:createCard(w,r)
	case http.MethodDelete:deleteCard(w,r)
	case http.MethodGET:getCards(w,r)
	case http.Methodput:updateCard(w,r)
	default:http.Error(w,"Method not allowed", http.StatusMethodNotAllowed)
	
}
	
}
func createcared(w http.ResponseWriter,r *http.Request){
var card Card
err := json.NewDecoder(r.Body).Decode(&card)
if err != nil{
	http.Error(w, err.Error(),http.StatusInternalServerError)
	return
}
id ,- = resualt.LastInserId()
card.Id = int(Id)
w .set("content_typ","appliction/json")
json.Newencoder(w).encode(card)
}
	func getcard(w http.Responsewriter, r *http*Request){

	}
func getcared(w Responsewriter , r *http.Request){
	rows,err =db.query()
}	
rows, err := db.Query("select cards.*,user.first_name,user.last_name from cards	join user on cards.owner_id = user.id")
if err != nil {
	http.Error(w, err.Error(), http.StatusInternalServerError)
	return
}
defer rows.Close()

var cards []Card

for rows.Next() {
	var card Card
	err := rows.Scan(&card.ID, &card.CardNumber, &card.BankName, &card.OwnerId)
	if err != nil {
		log.Println("Scan error:", err)
		continue
	}
	cards = append(cards, card)
}

if err := rows.Err(); err != nil {
	log.Println("Rows error:", err)
}

w.Header().Set("Content-Type", "application/json")
json.NewEncoder(w).Encode(cards)
}

func updateCard(w http.ResponseWriter, r *http.Request) {

idStr := r.URL.Query().Get("id")
id, err := strconv.Atoi(idStr)
if err != nil {
	http.Error(w, "Invalid ID", http.StatusBadRequest)
	return
}

var card Card
err = json.NewDecoder(r.Body).Decode(&card)
if err != nil {
	http.Error(w, err.Error(), http.StatusBadRequest)
	return
}

query := "UPDATE cards SET cards_number=?, bank_name=?, owner_id=? WHERE id=?"
_, err = db.Exec(query, card.CardNumber, card.BankName, card.OwnerId, id)
if err != nil {
	http.Error(w, err.Error(), http.StatusInternalServerError)
	return
}

w.Header().Set("Content-Type", "application/json")
json.NewEncoder(w).Encode(card)
}

func deleteCard(w http.ResponseWriter, r *http.Request) {

idStr := r.URL.Query().Get("id")
id, err := strconv.Atoi(idStr)
if err != nil {
	http.Error(w, "Invalid ID", http.StatusBadRequest)
	return
}

query := "DELETE FROM cards WHERE id=?"
_, err = db.Exec(query, id)
if err != nil {
	http.Error(w, err.Error(), http.StatusInternalServerError)
	return
}

w.Write([]byte("Card deleted successfully"))
}

