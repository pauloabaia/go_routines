// Implemente um programa em Go que simule três sensores funcionando em paralelo (por
// exemplo, temperatura, pressão e umidade). Cada sensor executa em uma goroutine e envia
// leituras aleatórias para um canal comum. O programa principal deve receber as leituras
// usando um select statement, imprimindo qual sensor enviou a mensagem.

package main

import (
	"fmt"
	"math/rand"
	"time"
)

type Reading struct { //utilizei ele pra na hr de printar ficar mais organizado (separa os dados)
	Sensor string
	Value  float64
	Unit   string
}

func main() {
	rand.Seed(time.Now().UnixNano()) //utilizei pra deixar saida mais legivel

	jobs := make(chan Reading)

	go func() {
		for {
			val := 15.0 + rand.Float64()*20.0 // 15..35 °C
			jobs <- Reading{"temperatura", val, "°C"}
			time.Sleep(2 * time.Second)
		}
	}()

	go func() {
		for {
			val := 30.0 + rand.Float64()*70.0 // 30..100 %
			jobs <- Reading{"umidade", val, "%"}
			time.Sleep(2 * time.Second)
		}
	}()

	go func() {
		for {
			val := 980.0 + rand.Float64()*70.0 // 980..1050 hPa
			jobs <- Reading{"pressao", val, "hPa"}
			time.Sleep(2 * time.Second)
		}
	}()

	for {
		select {
		case r := <-jobs:
			fmt.Printf("[%s] %.2f %s\n", r.Sensor, r.Value, r.Unit)
		}
	}
}
