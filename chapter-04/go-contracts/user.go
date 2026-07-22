package contracts

// User matches the chapter's TypeScript frontend contract:
//
//	interface User {
//	  id: string;
//	  email: string;
//	}
type User struct {
	ID    string `json:"id"`
	Email string `json:"email"`
}
