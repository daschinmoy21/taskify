package main 
import (
	"fmt"
	"log"
	"net/http"
	"github.com/daschinmoy21/taskify/internal/routes"
)

func main(){
	r := routes.RegisterRoutes()

	port := 8000
	fmt.Printf("Server Running on PORT 8000")
	log.Fatal(http.ServeAndListen(:8000,r))
}
