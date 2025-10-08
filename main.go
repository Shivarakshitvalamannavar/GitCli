package main

import (
	"encoding/json"
	"fmt"
	"os"
	"gitcli/Api"
)

type GitHubEvent struct{
	Type string `json:"type"`
	Repo struct {
		Name string `json:"name"`
	} `json:"repo"`
	CreatedAt string `json:"created_at"`
}


func main(){
	if len(os.Args)<2{
		fmt.Println("Usage : <username>")
		os.Exit(1)
	}
	username:=os.Args[1]
	fmt.Printf("Fetching GitHub activity for user: %s\n",username)
	data,err:=Api.FecthActivity(username)
	if err !=nil{
		fmt.Printf("Error fetching data: %v\n",err)
		return 
	}
	fmt.Println("Recent Activities:")
	fmt.Println("------------------")
	fmt.Println(string(data))
	var events []GitHubEvent
	err=json.Unmarshal(data,&events)
	if err !=nil{
		fmt.Printf("Error parsing data: %v\n",err)
		return
	}

	for i, e := range events {
		if i >= 5 {
			break
		}
		fmt.Printf("[%s] %s at %s\n", e.Type, e.Repo.Name, e.CreatedAt)
	}

}