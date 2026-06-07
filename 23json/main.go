package main

import (
	"encoding/json"
	"fmt"
)

type course struct {
	Name     string `json:"name"`
	Price    int `json:"price"`
	Platform string `json:"platform"`
	Password string `json:"password"`
	Tags     []string `json:"tags"`
}

func main() {
	fmt.Println("Here i will learn about JSON in Golang")
	EncodeJson()
	DecodeJson()
}

func EncodeJson(){
	courses := []course{
		{"ReactJs",5000,"Namaste.Dev","Tanishq@1234",[]string{"js","react.js","MERN"}},
		{"NodeJs",3000,"Namaste.Dev","Tanishq@1234",[]string{"js","nodejs","MERN"}},
		{"SystemDesign",10000,"Namaste.Dev","Tanishq@1234",nil},
	}


	//package this dta as a json data

	// finalJson,err := json.Marshal(courses);
	finalJson,err := json.MarshalIndent(courses,""," ");//indented data

	if err!=nil {
		panic(err)
	}

	fmt.Println(string(finalJson))
}

func DecodeJson(){
	jsonDataFromWeb := []byte(` 
	{
  		"name": "ReactJs",
		"price": 5000,
		"platform": "Namaste.Dev",
		"password": "Tanishq@1234",
		"tags": ["js","react.js","MERN"]
 	}
	`)

	var myCourses course 

	checkValid := json.Valid(jsonDataFromWeb)

	if checkValid{
		fmt.Println("JSON was valid")
		json.Unmarshal(jsonDataFromWeb,&myCourses)
		fmt.Printf("%#v\n",myCourses)
	}else{
		fmt.Println("JSON is not Valid")
	}

	//In some cases you don't want to create struct before taking json and you just want to use key val pair

	myOnlineData := make(map[string]interface{})
	json.Unmarshal(jsonDataFromWeb,&myOnlineData)

	for key,val := range(myOnlineData){
		fmt.Println(key," -> ",val)
	}
}
