package main

//This my backend API setup (Rizve)

import (
	"encoding/json"
	"fmt"
	"net/http"
)

func helloHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "hello world")
}

func aboutHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "I'm Habib, I'm youtuber. I am software engineer")
}

// ID jodi bor hater hoy tobe public & choto hater hoy tobe private
type Product struct {
	ID          int     `json:"id"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Price       float64 `json:"price"`
	ImgUrl      string  `json:"imgurl"`
}

var productList []Product

//GET function ->

func getProducts(w http.ResponseWriter, r *http.Request) { //w= response writer, r = Request
	handleCors(w)               //(Cors handle korlam)
	handePreflightRequest(w, r) //(Preflight Requst handle korlam)

	if r.Method != "GET" { //(get kina check korlam)
		http.Error(w, "Plz give me GET request", 400) //(error hole 400)
		return
	}

	sendData(w, productList, 200) //jodi get hoy productList Return kore disi browser e
}

//POST function ->

func createProduct(w http.ResponseWriter, r *http.Request) {
	handleCors(w)               //(Cors handle korlam)
	handePreflightRequest(w, r) //(Preflight Requst handle korlam)

	if r.Method != "POST" { //(post kina check korlam)
		http.Error(w, "Plz give me POST request", 400) //r.Method = get, put, patch , delete
		return
	}
	//(Notun Product json theke product e convert korlam (51-58 line) )
	var newProduct Product
	decoder := json.NewDecoder(r.Body)
	err := decoder.Decode(&newProduct)
	if err != nil {
		fmt.Println(err)
		fmt.Println(w, "Plz give me the json", 400)
		return //return na korle niche chole jabe, valid json kina check korte parbe na
	}

	newProduct.ID = len(productList) + 1 //(Product er ID dilam)

	productList = append(productList, newProduct) //(Product take amra productlist e rakhlam , store korlam)

	sendData(w, productList, 201) //(j product take ami banaisi setare ami send kore dilam)
}

// Handle Cors, Preflight,sendData Functions

// Handle Cors ->
func handleCors(w http.ResponseWriter) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET,POST,PUT,PATCH,DELETE,OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Habib")
	w.Header().Set("Content-Type", "application/json")
}

// Handle PreflightRequest
func handePreflightRequest(w http.ResponseWriter, r *http.Request) {
	if r.Method == "OPTIONS" {
		w.WriteHeader(200)
	}
}

// Handle SendData
func sendData(w http.ResponseWriter, data interface{}, statusCode int) { //data interface{} -> mane hocche jekuno data she kaj korbe.
	w.WriteHeader(statusCode)
	encoder := json.NewEncoder(w)
	encoder.Encode(data)
}

//The Main controller Of this Code

func main() {
	mux := http.NewServeMux() //router

	mux.HandleFunc("/hello", helloHandler) //route

	mux.HandleFunc("/about", aboutHandler) //route

	mux.HandleFunc("/products", getProducts) //route

	mux.HandleFunc("/createproducts", createProduct) //route

	fmt.Println("Server running in : 8080")

	//Api
	//mux.HandleFunc("/products", getProducts)

	err := http.ListenAndServe(":8080", mux) //Faled to start the server
	if err != nil {
		fmt.Println("Error starting the server", err)
	}
}

// init function
func init() {
	prod1 := Product{
		ID:          1,
		Title:       "Orange",
		Description: "Orange is delicious ,I love Orange",
		Price:       100,
		ImgUrl:      "https://www.shutterstock.com/shutterstock/photos/2053015835/display_1500/stock-photo-orange-with-sliced-and-green-leaves-isolated-on-white-background-2053015835.jpg",
	}

	prod2 := Product{
		ID:          2,
		Title:       "Apple",
		Description: "Apple  is tasty ,I love Apple",
		Price:       100,
		ImgUrl:      "https://media.istockphoto.com/id/184276818/photo/red-apple.jpg?s=612x612&w=0&k=20&c=NvO-bLsG0DJ_7Ii8SSVoKLurzjmV0Qi4eGfn6nW3l5w=",
	}

	prod3 := Product{
		ID:          3,
		Title:       "Banana",
		Description: "Banana  is healthy ,But i dont eat banana",
		Price:       100,
		ImgUrl:      "https://upload.wikimedia.org/wikipedia/commons/thumb/8/8a/Banana-Single.jpg/2324px-Banana-Single.jpg",
	}

	prod4 := Product{
		ID:          4,
		Title:       "Angur fol",
		Description: "Angur fol is good for patient , But i dont eat angur fol",
		Price:       150,
		ImgUrl:      "https://www.planetayurveda.com/pa-wp-images/grapes.jpg",
	}

	prod5 := Product{
		ID:          5,
		Title:       "Mango",
		Description: "Mango is tasty , I love to eat Mango",
		Price:       500,
		ImgUrl:      "https://media.istockphoto.com/id/980812590/photo/fresh-raw-mangoes.jpg?s=612x612&w=0&k=20&c=cMyKeUk3tv0r295jMTZiWLCZ_WAAsajJqR9cnafq7PA=",
	}

	prod6 := Product{
		ID:          6,
		Title:       "JackFruit",
		Description: "JackFruit is seosonal , I don't like so much",
		Price:       500,
		ImgUrl:      "https://t3.ftcdn.net/jpg/03/12/06/56/360_F_312065659_U2VTxKl7eLCsIpxohSbPSXf4lAQh76LS.jpg",
	}

	productList = append(productList, prod1)
	productList = append(productList, prod2)
	productList = append(productList, prod3)
	productList = append(productList, prod4)
	productList = append(productList, prod5)
	productList = append(productList, prod6)

}
