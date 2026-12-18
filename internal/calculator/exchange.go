package calculator

import (
	"io" 
	"encoding/json"
	//"fmt"
	"strconv"
)

const ENDPOINT_EXCHANGE string = "https://economia.awesomeapi.com.br/json/last/USD-BRL"

type USDToBRLResponse struct {
    USDBRL struct {
        Bid string `json:"bid"`
        Code string `json:"code"`
    } `json:"USDBRL"`
}

func USDToBRL(client *Client, infraCost float64) (float32, float64) {
    resp, err := client.httpClient.Get(ENDPOINT_EXCHANGE)

    if err != nil {
        //fmt.Println("ERRO HTTP:", err)
        return 500, 0
    }
    defer resp.Body.Close()

    //fmt.Println("HTTP STATUS:", resp.Status)

    body, err := io.ReadAll(resp.Body)
    if err != nil {
        //fmt.Println("ERRO READ:", err)
        return 500, 0
    }

    //fmt.Println("JSON RECEBIDO:", string(body))

    if resp.StatusCode != 200 {
        //fmt.Println("ERRO STATUS CODE:", resp.StatusCode)
        return float32(resp.StatusCode), 0
    }

    var bodyJson USDToBRLResponse

    if err := json.Unmarshal(body, &bodyJson); err != nil {
        //fmt.Println("ERRO JSON:", err)
        return 500, 0
    }

    //fmt.Printf("BID RECEBIDO: %f\n", bodyJson.USDBRL.Bid)

	bid, err := strconv.ParseFloat(bodyJson.USDBRL.Bid, 64)
	if err != nil {
    	return 500, 0
	}

    exchangeValue := infraCost * bid

    return 200, exchangeValue
}