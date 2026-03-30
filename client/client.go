package main

import (
	"context"
	"log"
	"time"

	pb "grpc-student/studentpb"
	"google.golang.org/grpc"
)

func main() {
	conn, err := grpc.Dial("localhost:50051", grpc.WithInsecure())
	if err != nil {
		log.Fatalf("Could not connect: %v", err)
	}
	defer conn.Close()

	client := pb.NewStudentServiceClient(conn)

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	// 🔹 GetStudent
	res, err := client.GetStudent(ctx, &pb.StudentRequest{Id: 101})
	if err != nil {
		log.Fatalf("Error: %v", err)
	}

	log.Println("Single Student:")
	log.Println(res)

	// 🔹 ListStudents (ต้องอยู่ใน main!)
	resList, err := client.ListStudents(ctx, &pb.Empty{})
	if err != nil {
		log.Fatalf("Error: %v", err)
	}

	log.Println("Student List:")
	for _, s := range resList.Student {
		log.Println(s)
	}
}
