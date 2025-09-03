## 1. Понятие функции

Функция — это блок операторов, который решает задачу.  
Главное — **повторное использование** и **читаемость**.

[Пример:](1_geeting/main.go)

```go
package main

import "fmt"

func greet() {
	fmt.Println("Hello, Go!")
}

func main() {
	greet() // Вызываем один и тот же код в разных местах
	greet()
}

```

Применение функций спасает от дублирования. Например, проверку авторизации мы пишем один раз в функции, а не вставляем в
каждый хендлер.

----------

## 2. Сигнатура функции

Сигнатура = имя + параметры + возвращаемые значения.

### Без аргументов и без возвращаемого значения:

```go
func sayHello() {
fmt.Println("Привет!")
}

```

### С аргументами и возвращаемым значением:

```go
func add(a, b int) int {
return a + b
}

```

### Несколько возвращаемых значений:

[Пример:](2_divideAndRemainder/main.go)

```go
func divideAndRemainder(dividend, divisor int) (int, int) {
quot := dividend / divisor
rem := dividend % divisor
return quot, rem
}

func main() {
q, r := divideAndRemainder(10, 3)
fmt.Println("Частное:", q, "Остаток:", r)
}

```

[Пример с обработкой деления на ноль:](3_divideAndRemainder/main.go)

### Именованные результаты:

[Пример:](4_namedResult/main.go)

```go
func divideAndRemainder2(dividend, divisor int) (quot, rem int) {
quot = dividend / divisor
rem = dividend % divisor
return // "голый return"
}

```

В реальном коде лучше **явно указывать return с переменными** — это выглядит очевиднее.

----------

## 3. Виды функций

### Обычные функции:

```go
func multiply(a, b int) int {
return a * b
}

```

### Анонимные функции:

```go
package main

import "fmt"

func main() {
	add := func(a, b int) int {
		return a + b
	}

	fmt.Println(add(2, 3))
}

```

Применение - вспомогательные: сортировка, фильтрация, быстрый хэндлер в HTTP.

### Замыкания:

[ПримерЖ](5_closure/main.go)

```go
func makeCounter() func () int {
count := 0
return func () int {
count++
return count
}
}

func main() {
counter := makeCounter()
fmt.Println(counter()) // 1
fmt.Println(counter()) // 2
fmt.Println(counter()) // 3
}

```

----------

## 4. Передача аргументов

### По значению (default в Go):

[Пример:](6_copyArg/main.go)

```go
func modifyValue(x int) {
x = 10
}

func main() {
value := 5
modifyValue(value)
fmt.Println(value) // 5 — значение не изменилось
}

```

### По ссылке (через указатель):

```go
func modifyValueByPointer(x *int) {
*x = 10
}

func main() {
value := 5
modifyValueByPointer(&value)
fmt.Println(value) // 10 — изменилось
}

```

Важно: в Go даже указатели передаются **по значению**. То есть сама ссылка копируется.

**Пример из практики:**  
Если у нас есть структура `User` на 10 полей, передавать её по значению = копировать все поля. В реальном коде
используем `*User`.

----------

## 5. Области видимости

### Глобальная:

```go
var globalVar = 100

func main() {
fmt.Println(globalVar)
}

```

### Локальная:

```go
func example() {
local := 42
fmt.Println(local)
}

```

### Блочная:

```go
func main() {
x := 10
if x > 5 {
y := 20
fmt.Println(y)
}
// y недоступна здесь
}

```

Глобальные переменные — зло, редко допустимо (например, логгер или пул соединений), но лучше использовать dependency
injection.

----------

## 6. Рекомендации

- **Компактность** — функция ≤ 20 строк.

- **Правило одной операции** — функция должна делать что-то одно.

- **Правило понижения** — чем ниже уровень абстракции, тем меньше функция.

**Плохой пример:**

```go
func HandleRequest(w http.ResponseWriter, r *http.Request) {
// парсим JSON
// валидируем
// пишем в базу
// шлём ответ
}

```

**Хороший пример:**

```go
func parseJSON(r *http.Request) (User, error) { ... }
func validateUser(u User) error { ... }
func saveUser(u User) error { ... }
func respondOK(w http.ResponseWriter) { ... }

```

Такой код читается и тестируется в разы лучше.

----------

## 7. Практическая часть

Рассмотрим мини-программу, которая показывает сразу несколько вещей:
[К коду](7_generalizing_example/main.go)

```go
package main

import (
	"fmt"
	"sort"
)

func main() {
	// 1. Обычная функция
	fmt.Println(add(2, 3))

	// 2. Анонимная функция
	numbers := []int{5, 2, 9, 1}
	sort.Slice(numbers, func(i, j int) bool {
		return numbers[i] < numbers[j]
	})
	fmt.Println(numbers)

	// 3. Замыкание
	counter := makeCounter()
	fmt.Println(counter(), counter(), counter())

	// 4. Передача по значению и по указателю
	val := 5
	modifyValue(val)
	fmt.Println("По значению:", val)

	modifyValueByPointer(&val)
	fmt.Println("По указателю:", val)
}

func add(a, b int) int {
	return a + b
}

func makeCounter() func() int {
	count := 0
	return func() int {
		count++
		return count
	}
}

func modifyValue(x int) {
	x = 10
}

func modifyValueByPointer(x *int) {
	*x = 10
}

```
[К коду](8_varFunc/main.go)
----------

## 8. Завершение

Подводим итог:

- функции — основа Go,

- важно не только знать синтаксис, но и правильно проектировать,

- замыкания и анонимные функции — мощный инструмент (для краткой реализации логики без необходимости создавать отдельную
  именованную функцию,  "захват" переменных из внешней области видимости),

- аргументы всегда передаются по значению (копируются), но можно работать через указатели,

- пишем функции короткие и понятные.

