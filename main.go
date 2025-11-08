package main
import (
	"fmt"
	"miFirstProject/utils"
)
	


var p int = 55

type Persona struct{
	Name string
	LastName string
	Age int

}
var p2 Persona = Persona{
	"Yoeny", "Caballero", 41,
}

func ispar(n int) bool{
	return n%2 == 0	
}
func main(){
	var numeros []int
	j, i := 42, 2701
	fmt.Printf("El valor de i: %d y el de j: %d \n", i, j)
	fmt.Printf("LA suma de %d + %d es: %d \n", j, p, j+p)
	fmt.Printf("La persona se llama %s \n", p2.Name)
	numeros = append(numeros,j, i, p)
	fmt.Println(numeros)
    for _, n :=range numeros{
		if ispar(n){
			fmt.Printf("El numero %d es par \n", n)
		} else {
			fmt.Printf("El numero %d es impar \n", n)
		}
	}
	a:=make([]int, 0, 5)
	a = append(a, 45, 67, 78, 65, 89, 68,90)
	fmt.Println(a)
	fmt.Printf("Este es el valor de x desde el paquete utils: %s \n", utils.TestUtil())
	utils.TestValueVariables()
	utils.NoDuplica()
	x:= 50
	utils.CambioXValor(x)
	fmt.Printf("cambio x Valor: %d \n", x)
	utils.CambioXReferencia(&x)
	fmt.Printf("cambio x Referencia: %d \n", x)
}