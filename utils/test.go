package utils

import (
	"fmt"
	"strconv"
)

func TestUtil() string{
	x:= 10
	return "El valor de x es: " +  strconv.Itoa(x)
}

func TestValueVariables(){
	y:=20
	fmt.Printf("Valor de y: %d \n", y)
	fmt.Printf("Referencia de y: %d \n", &y)
	c := &y
	fmt.Printf("C tiene la direccion de memoria de y: %d \n", c)
	fmt.Printf("El valor de c es el de y porque c es un puntero: %d \n", *c)
}

func duplicar(n int) {
	n = n * 2
}

func duplicarXReferencia(n *int)  {
	*n = *n * 2
}

func NoDuplica()  {
	x:=30
	duplicar(x)
	fmt.Printf("Valor x se mantiene igual, porque lo que hace es una copia: %d \n", x)
	duplicarXReferencia(&x)
	fmt.Printf("Ahora el valor de x se duplica porque se esta pasando por referencia o sea apunta al valor original: %d \n", x)
}

func CambioXReferencia(n *int)  {
	*n= 100
}
func CambioXValor(n int){
	n = 200
}

