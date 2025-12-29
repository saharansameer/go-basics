package db

var Authors = []AuthorModel{
	{Fullname: "John Doe", Website: "johndoe.dev"},
	{Fullname: "Alice Smith", Website: "alicesmith.io"},
	{Fullname: "Bob Martin", Website: "cleancode.org"},
	{Fullname: "Robert Brown", Website: "robertbrown.dev"},
	{Fullname: "Emily Clark", Website: "emilyclark.io"},
}

var Courses = []CourseModel{
	{Id: "1", Name: "Go Basics", Price: "499", Author: &Authors[0]},
	{Id: "2", Name: "Advanced Go", Price: "799", Author: &Authors[0]},
	{Id: "3", Name: "Go Concurrency", Price: "999", Author: &Authors[0]},

	{Id: "4", Name: "Web Development", Price: "599", Author: &Authors[1]},
	{Id: "5", Name: "REST APIs", Price: "699", Author: &Authors[1]},
	{Id: "6", Name: "Microservices", Price: "899", Author: &Authors[1]},

	{Id: "7", Name: "Clean Code", Price: "499", Author: &Authors[2]},
	{Id: "8", Name: "Design Patterns", Price: "799", Author: &Authors[2]},
	{Id: "9", Name: "Refactoring", Price: "699", Author: &Authors[2]},

	{Id: "10", Name: "System Design", Price: "999", Author: &Authors[3]},
	{Id: "11", Name: "Scalable Systems", Price: "1099", Author: &Authors[3]},
	{Id: "12", Name: "Distributed Systems", Price: "1299", Author: &Authors[3]},

	{Id: "13", Name: "Cloud Fundamentals", Price: "599", Author: &Authors[4]},
	{Id: "14", Name: "Docker & Kubernetes", Price: "899", Author: &Authors[4]},
	{Id: "15", Name: "DevOps Basics", Price: "699", Author: &Authors[4]},
}