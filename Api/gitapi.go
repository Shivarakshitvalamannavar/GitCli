package Api

import (
	"fmt"
	"io"
	"net/http"
)

func FecthActivity(username string) ([]byte,error){
	url:=fmt.Sprintf("https://api.github.com/users/%s/events",username)
	resp,err:=http.Get(url)
	if err !=nil{
		return nil,err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("failed to fetch data: %s", resp.Status)
	}

	data,err:=io.ReadAll(resp.Body)
	if err !=nil{
		return nil,err
	}
	return data,nil
}