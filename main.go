package main

import (
	"fmt"
)

func main() {
	// int
	var defaultInt int
	myInt := 2
	fmt.Println(defaultInt)
	fmt.Println(myInt)

	//int8
	//int16
	//int32
	//int64

	//vint8
	//vint16
	//vint32
	//vint64

	var myInt8 int8 = 127    //максималка для int8
	var myUInt8 uint16 = 255 //максималка для vint8
	var myByte byte = 255    //byte -- альтернатива для vint8

	fmt.Println(myInt8)
	fmt.Println(myUInt8)
	fmt.Println(myByte)

	//float

	//float32 -- 7 знаков точности
	//float64 -- 15 знаков точности (по умолчанию)

	var defaultFloat float64
	myFloat := 3.14159
	var myFloat32 float32 = 3.14

	fmt.Println(defaultFloat)
	fmt.Println(myFloat)
	fmt.Println(myFloat32)

	var defaultString string
	myString := "Hello World"

	fmt.Println(defaultString)
	fmt.Println(myString)

	multilineString := `Это
Многострочка`
	fmt.Println(multilineString)

	//Rune -- одиночный символ Unicoce ''

	var myRune rune = 'A'
	var russianRune rune = 'Я'
	var emojiRune rune = '🎭'

	fmt.Printf("Символ %c, Код %d\n", myRune, myRune)
	fmt.Printf("Символ %c, Код %d\n", russianRune, russianRune)
	fmt.Printf("Символ %c, Код %d\n", emojiRune, emojiRune)

	//bool -- true/false

	var defaultBool bool
	myBoolTrue := true
	myBoolFalse := false

	fmt.Println(defaultBool)
	fmt.Println(myBoolTrue)
	fmt.Println(myBoolFalse)

	intVal := 10
	floatVal := 3.5

	//result := intVal + floatVal
	result := float64(intVal) + floatVal

	intResult := intVal + int(floatVal) // floatVal = 3.5 => 3
	fmt.Println(result)
	fmt.Println(intResult)

	//strconv string(65) -- 65 -- "A"

	strangeString := string(65)
	fmt.Printf("string(65) = %s\n", strangeString)

	someVar := 42
	someFloat := 3.14159
	someString := "Hello World"

	fmt.Printf("Тип %v -- %T\n", someVar, someVar)
	fmt.Printf("Тип %v -- %T\n", someFloat, someFloat)
	fmt.Printf("Тип %v -- %T\n", someString, someString)
}
