package main

import (
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
)

//Model for user Data

type Course struct{
	CourseId string `json:"courseid"`
	CourseName string `json:"coursename"`
	CoursePrice int `json:"price"`
	Author *Author `json:"author"`
}
type Author struct{
	Fullname string `json:"fullname"`
	Website string `json:"website"`
}

//fakeDB
var courses []Course


//middleware, helper
func (c *Course) IsEmpty()bool{
	// return c.CourseId == "" && c.CourseName == ""
	return c.CourseName == ""
}

func main() {
	r := chi.NewRouter()


	//seeding of data

	courses = append(courses,
	Course{
		CourseId:    "1",
		CourseName:  "ReactJs",
		CoursePrice: 299,
		Author: &Author{
			Fullname: "Tanishq",
			Website:  "www.tanishqsaxena.xyz",
		},
	},
	Course{
		CourseId:    "2",
		CourseName:  "NodeJs",
		CoursePrice: 399,
		Author: &Author{
			Fullname: "John Doe",
			Website:  "www.johndoe.dev",
		},
	},
	Course{
		CourseId:    "3",
		CourseName:  "GoLang",
		CoursePrice: 499,
		Author: &Author{
			Fullname: "Jane Smith",
			Website:  "www.janesmith.io",
		},
	},
)

	r.Get("/",serveHome)
	r.Get("/getOneCourse/{id}",getOneCourse)
	r.Get("/getAllCourse",getAllCourses)
	r.Post("/createOneCourse",createOneCourse)
	r.Post("/updateCourse/{id}",updateOneCourse)
	log.Fatal(http.ListenAndServe(":9999",r))
}

//controllers - file

//serve home route 

func serveHome(w http.ResponseWriter,r *http.Request){
	w.Write([]byte("<h1>Hey you wil now use my Go Api</h1>"))
}

func getAllCourses(w http.ResponseWriter,r *http.Request){
	fmt.Println("Get All Courses");
	w.Header().Set("Content-Type","application/json")
	data,_ := json.MarshalIndent(courses,""," ")

	w.Write(data)
}
func getOneCourse(w http.ResponseWriter,r *http.Request){
	params := chi.URLParam(r,"id")
	fmt.Println(params);

	for i:=0;i<len(courses);i++{
		if courses[i].CourseId == params{
			json.NewEncoder(w).Encode(courses[i])
			return
		}
	}
	json.NewEncoder(w).Encode("No Courses Found");
	
}

func createOneCourse(w http.ResponseWriter,r *http.Request){
	w.Header().Set("Content-Type","application/json")

	if r.Body == nil{
		json.NewEncoder(w).Encode("Plaease send some ")
		return
	}

	var course Course;

	_ = json.NewDecoder(r.Body).Decode(&course)

	if(course.IsEmpty()){
		json.NewEncoder(w).Encode("Hey please enter the valid data")
		return
	}

	//generate a new CourseId and convert into string

	course.CourseId = strconv.Itoa(rand.Intn(100))
	courses = append(courses, course);
	json.NewEncoder(w).Encode(course)
	

}

func updateOneCourse(w http.ResponseWriter,r *http.Request){
	params := chi.URLParam(r,"id")
	
	for index,course := range courses{
		if course.CourseId == params{
			courses = append(courses[ : index],courses[index+1 :]...)
			var course Course
			json.NewDecoder(r.Body).Decode(&course)
			courses = append(courses, course)
			json.NewEncoder(w).Encode(course)
			return
		}
	}

	
}