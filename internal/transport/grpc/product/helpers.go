package product

import "google.golang.org/grpc/codes"
import "google.golang.org/grpc/status"

func invalidArgument(msg string) error {
	return status.Error(codes.InvalidArgument, msg)
}

func notFound(msg string) error {
	return status.Error(codes.NotFound, msg)
}
