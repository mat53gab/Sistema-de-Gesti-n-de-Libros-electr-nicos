package main

import (
	"fmt"
)

type Libro struct {
	ID      int
	Titulo  string
	Autor   string
	Formato string
}

var libros []Libro
var siguienteID = 1

func main() {
	for {
		fmt.Println("\n Sistema de Gestión de Libros Electrónicos")
		fmt.Println("1. Mostrar libros")
		fmt.Println("2. Agregar libro")
		fmt.Println("3. Salir")

		var opcion int
		fmt.Print("Elige una opción: ")
		fmt.Scan(&opcion)

		switch opcion {
		case 1:
			mostrarLibros()
		case 2:
			agregarLibro()
		case 3:
			fmt.Println("Saliendo del sistema...")
			return
		default:
			fmt.Println("Opción no válida")
		}
	}
}

func mostrarLibros() {
	if len(libros) == 0 {
		fmt.Println("No hay libros registrados.")
		return
	}
	for _, l := range libros {
		fmt.Println("────────────────────────────")
		fmt.Println("Título : ", l.Titulo)
		fmt.Println("Autor  : ", l.Autor)
		fmt.Println("Formato: ", l.Formato)
	}
	fmt.Println("────────────────────────────")
}

func agregarLibro() {
	var titulo, autor, formato string
	fmt.Print("Título: ")
	fmt.Scan(&titulo)
	fmt.Print("Autor: ")
	fmt.Scan(&autor)
	fmt.Print("Formato (pdf, epub, etc.): ")
	fmt.Scan(&formato)

	libro := Libro{ID: siguienteID, Titulo: titulo, Autor: autor, Formato: formato}
	libros = append(libros, libro)
	siguienteID++

	fmt.Println("Libro agregado con éxito.")
}
