package main

import ("fmt";"net/http";"os")
func main(){port:=os.Getenv("PORT");if port==""{port="8080"};http.HandleFunc("/",func(w http.ResponseWriter,r *http.Request){w.Header().Set("Content-Type","text/html; charset=utf-8");fmt.Fprintf(w,"<h1>Go Cathena berhasil</h1><p>Env: %s</p>",os.Getenv("CATHENA_EXAMPLE"))});http.ListenAndServe("0.0.0.0:"+port,nil)}
