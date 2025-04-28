package common

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type H struct {
	Code int         `json:"code"` // 1: 成功，0: 失败
	Msg  string      `json:"msg"`
	Data interface{} `json:"data"`
}

type L struct {
	Code    int         `json:"code"` // 1: 成功，0: 失败
	Msg     string      `json:"msg"`
	Records interface{} `json:"recourds"`
	Total   interface{} `json:"total"`
}

type LV2 struct {
	Code    int    `json:"code"` // 1: 成功，0: 失败
	Msg     string `json:"msg"`
	Records any    `json:"records"`
	Total   any    `json:"total"`
}

func Resp(w http.ResponseWriter, code int, data interface{}, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	h := H{
		Code: code,
		Data: data,
		Msg:  msg,
	}
	ret, err := json.Marshal(h)
	if err != nil {
		fmt.Println(err)
	}
	w.Write(ret)
}

func RespList(w http.ResponseWriter, code int, records interface{}, total interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	h := L{
		Code:    code,
		Records: records,
		Total:   total,
	}
	ret, err := json.Marshal(h)
	if err != nil {
		fmt.Println(err)
	}
	w.Write(ret)
}

func RespListV2(w http.ResponseWriter, code int, records interface{}, total interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	h := LV2{
		Code:    code,
		Records: records,
		Total:   total,
	}
	ret, err := json.Marshal(h)
	if err != nil {
		fmt.Println(err)
	}
	w.Write(ret)
}

func RespFail(w http.ResponseWriter, msg string) {
	w.Header().Set("Content-Type", "application/json")
	h := H{
		Code: 0,
		Msg:  msg,
	}
	ret, err := json.Marshal(h)
	if err != nil {
		fmt.Println(err)
	}
	w.Write(ret)
}

func RespOK(w http.ResponseWriter, msg string) {
	w.Header().Set("Content-Type", "application/json")
	h := H{
		Code: 1,
		Msg:  msg,
	}
	ret, err := json.Marshal(h)
	if err != nil {
		fmt.Println(err)
	}
	w.Write(ret)
}
func RespOKList(w http.ResponseWriter, data interface{}, total interface{}) {
	RespList(w, 1, data, total)
}
