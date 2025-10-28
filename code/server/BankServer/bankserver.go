package main

import (
	proto "Assignment_2/P3/protofiles/bank_gateway"
	"context"
	"encoding/csv"
	"fmt"
	"log"
	"net"
	"os"
	"strconv"
	"sync"
	"google.golang.org/grpc"
)

type User struct {
	Name          string
	BankAccountNo int64
	BankName      string
	Balance       int64
	Token  		  string 
}

type BankServer struct {
	proto.UnimplementedBankAndGatewayServer
	Users        []User
	UserFilePath string
	mu           sync.Mutex
}

func loadUsersFromFile(filePath string) ([]User, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to open file: %v", err)
	}
	defer file.Close()

	reader := csv.NewReader(file)
	rows, err := reader.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("failed to read CSV file: %v", err)
	}

	var users []User
	for _, row := range rows {
		if len(row) < 4 {
			continue 
		}

		bankAccountNo, err := strconv.ParseInt(row[1], 10, 64)
		if err != nil {
			continue 
		}

		balance, err := strconv.ParseInt(row[3], 10, 64)
		if err != nil {
			continue 
		}

		users = append(users, User{
			Name:          row[0],
			BankAccountNo: bankAccountNo,
			BankName:      row[2],
			Balance:       balance,
		})
	}
	return users, nil
}


func (bs *BankServer) RegisterUserBank(ctx context.Context, req *proto.RegisterUserWithBank) (*proto.ReplyRegisterUserWithBank, error) {
	fmt.Println("Registering user with bank")
	bs.mu.Lock()
	defer bs.mu.Unlock()
	for _, user := range bs.Users {
		if user.BankAccountNo == req.BankAccountNo  {
			fmt.Println("User already exists")
			return &proto.ReplyRegisterUserWithBank{
				ErrCode:  proto.ErrorCodeBankServer_ERROR_USER_ALREADY_EXISTS_BANK,
			}, nil
		}
	}
	bs.Users = append(bs.Users, User{Name: req.Name, BankAccountNo: req.BankAccountNo, BankName: req.BankName, Balance: 0,Token:req.Token})
	
	response := &proto.ReplyRegisterUserWithBank{}
	file, err := os.OpenFile(bs.UserFilePath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {

		return nil, fmt.Errorf("error adding to file")
	}
	defer file.Close()

	
	userData := fmt.Sprintf("%s,%d,%s,%d,%s\n", req.Name, req.BankAccountNo, req.BankName,0,req.Token)

	if _, err := file.WriteString(userData); err != nil {
		return nil, fmt.Errorf("failed to write to file: %v", err)
	}	
	response.ErrCode = proto.ErrorCodeBankServer_ERROR_OK_BANK
	return response, nil
}

func (bs *BankServer) BalanceCheckBank(ctx context.Context, req *proto.BalanceWithBank) (*proto.ReplyBalanceWithBank, error) {
	response := &proto.ReplyBalanceWithBank{}
	for i := range bs.Users {
		if bs.Users[i].BankAccountNo == req.AccountNo && bs.Users[i].BankName == req.BankName && bs.Users[i].Token==req.Token{
			response.Balance = bs.Users[i].Balance
			response.ErrCode = proto.ErrorCodeBankServer_ERROR_OK_BANK
			return response, nil

		}
	}
	response.ErrCode = proto.ErrorCodeBankServer_ERROR_USER_DOES_NOT_EXIST_BANK
	return response, nil
}


func (bs *BankServer) AddUserBalance(accountNo int64, amount int64) error {

	file, err := os.Open(bs.UserFilePath)
	if err != nil {
		return fmt.Errorf("failed to open file: %v", err)
	}
	defer file.Close()

	reader := csv.NewReader(file)
	records, err := reader.ReadAll()
	if err != nil {
		return fmt.Errorf("failed to read file: %v", err)
	}

	found := false
	for i, record := range records {
		if len(record) < 4 {
			continue
		}

		accNo, err := strconv.ParseInt(record[1], 10, 64)
		if err != nil {
			continue
		}
		balance, err := strconv.ParseInt(record[3], 10, 64)
		if err != nil {
			continue
		}

		if accNo == accountNo {
			
				newBalance := balance + amount
				fmt.Println("New balance is",newBalance)
				records[i][3] = fmt.Sprintf("%d", newBalance)
				found = true
				break
		}
	}

	if !found {
		return fmt.Errorf("user with account number %d not found", accountNo)
	}

	// Write updated data back to the file
	file, err = os.OpenFile(bs.UserFilePath, os.O_WRONLY|os.O_TRUNC, 0644)
	if err != nil {
		return fmt.Errorf("failed to open file for writing: %v", err)
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	if err := writer.WriteAll(records); err != nil {
		return fmt.Errorf("failed to write updated data: %v", err)
	}

	return nil
}

func (bs *BankServer) ModifyUserBalance(accountNo int64, amount int64) error {

	file, err := os.Open(bs.UserFilePath)
	if err != nil {
		return fmt.Errorf("failed to open file: %v", err)
	}
	defer file.Close()

	reader := csv.NewReader(file)
	records, err := reader.ReadAll()
	if err != nil {
		return fmt.Errorf("failed to read file: %v", err)
	}

	found := false
	for i, record := range records {
		if len(record) < 4 {
			continue
		}

		accNo, err := strconv.ParseInt(record[1], 10, 64)
		if err != nil {
			continue
		}
		balance, err := strconv.ParseInt(record[3], 10, 64)
		if err != nil {
			continue
		}

		if accNo == accountNo {
			if balance >= amount {
				newBalance := balance - amount
				fmt.Println("New balance after cut is ",newBalance)
				records[i][3] = fmt.Sprintf("%d", newBalance)
				found = true
				break
			} else {
				return fmt.Errorf("insufficient balance")
			}
		}
	}

	if !found {
		return fmt.Errorf("user with account number %d not found", accountNo)
	}


	file, err = os.OpenFile(bs.UserFilePath, os.O_WRONLY|os.O_TRUNC, 0644)
	if err != nil {
		return fmt.Errorf("failed to open file for writing: %v", err)
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	if err := writer.WriteAll(records); err != nil {
		return fmt.Errorf("failed to write updated data: %v", err)
	}

	return nil
}

func (bs *BankServer) WithdrawFromBank(ctx context.Context, req *proto.WithdrawWithBank) (*proto.ReplyWithdrawWithBank, error) {
	bs.mu.Lock()
	defer bs.mu.Unlock()
	response := &proto.ReplyWithdrawWithBank{}
	for i := range bs.Users {
		if bs.Users[i].BankAccountNo == req.AccountNo && bs.Users[i].BankName == req.BankName && bs.Users[i].Token==req.Token {
			if bs.Users[i].Balance >= req.Amount {
				err := bs.ModifyUserBalance(req.AccountNo, req.Amount)
				if err != nil {
					response.ErrCode = proto.ErrorCodeBankServer_ERROR_INVALID_ACCOUNT_BANK
					return response,nil
				} else {
					response.ErrCode = proto.ErrorCodeBankServer_ERROR_OK_BANK
				}

				bs.Users[i].Balance = bs.Users[i].Balance - req.Amount
				response.ErrCode = proto.ErrorCodeBankServer_ERROR_OK_BANK
				return response, nil

			} else {
				response.ErrCode = proto.ErrorCodeBankServer_ERROR_INSUFFICIENT_BALANCE_BANK
				return response, nil

			}
		}
	}
	response.ErrCode = proto.ErrorCodeBankServer_ERROR_USER_DOES_NOT_EXIST_BANK
	return response, nil
}

func (bs *BankServer) DepositBank(ctx context.Context, req *proto.DepositWithBank) (*proto.ReplyDepositWithBank, error) {
	bs.mu.Lock()
	defer bs.mu.Unlock()
	response := &proto.ReplyDepositWithBank{}
	if req.Commit  {
		if req.TransactionType == "SELF" {
			for i := range bs.Users {
				if bs.Users[i].BankAccountNo == req.AccountNo && bs.Users[i].BankName == req.BankName && bs.Users[i].Token==req.Token {
				
					err := bs.AddUserBalance(req.AccountNo, req.Amount)
					if err != nil {
						response.ErrCode = proto.ErrorCodeBankServer_ERROR_ABORT_BANK
						return response, nil
					} else {
						response.ErrCode = proto.ErrorCodeBankServer_ERROR_OK_BANK
					}

					bs.Users[i].Balance = bs.Users[i].Balance + req.Amount
					response.ErrCode = proto.ErrorCodeBankServer_ERROR_OK_BANK
					return response, nil

				}
			}
			response.ErrCode = proto.ErrorCodeBankServer_ERROR_INVALID_ACCOUNT_BANK
			return response, nil
		} else {
			if req.AccountType == "SENDER" {
				for i := range bs.Users {
					if bs.Users[i].BankAccountNo == req.AccountNo && bs.Users[i].BankName == req.BankName && bs.Users[i].Token==req.Token {
						if bs.Users[i].Balance >= req.Amount {
						fmt.Println("Here1111")

							err := bs.ModifyUserBalance(req.AccountNo, req.Amount)
							if err != nil {
								response.ErrCode = proto.ErrorCodeBankServer_ERROR_INVALID_ACCOUNT_BANK
								return response, nil
							} else {
								response.ErrCode = proto.ErrorCodeBankServer_ERROR_OK_BANK
							}

							bs.Users[i].Balance = bs.Users[i].Balance - req.Amount
							response.ErrCode = proto.ErrorCodeBankServer_ERROR_OK_BANK
							return response, nil

						} else {
							response.ErrCode = proto.ErrorCodeBankServer_ERROR_INSUFFICIENT_BALANCE_BANK
							return response, nil

						}
					}
				}
				response.ErrCode = proto.ErrorCodeBankServer_ERROR_USER_DOES_NOT_EXIST_BANK
				return response, nil
			} else {
				for i := range bs.Users {
					if bs.Users[i].BankAccountNo == req.AccountNo && bs.Users[i].BankName == req.BankName && bs.Users[i].Token==req.Token {
						
						err := bs.AddUserBalance(req.AccountNo, req.Amount)
						if err != nil {
							response.ErrCode = proto.ErrorCodeBankServer_ERROR_ABORT_BANK
							return response, nil
						} else {
							response.ErrCode = proto.ErrorCodeBankServer_ERROR_OK_BANK
						}

						bs.Users[i].Balance = bs.Users[i].Balance + req.Amount
						response.ErrCode = proto.ErrorCodeBankServer_ERROR_OK_BANK
						return response, nil

					}
				}
				response.ErrCode = proto.ErrorCodeBankServer_ERROR_USER_DOES_NOT_EXIST_BANK
				return response, nil
			}
		}
	} else {
		if req.AccountType == "SENDER" {
			for i := range bs.Users {
				if bs.Users[i].BankAccountNo == req.AccountNo && bs.Users[i].BankName == req.BankName && bs.Users[i].Token==req.Token{
					if bs.Users[i].Balance >= req.Amount {
						fmt.Println("Here")
						response.ErrCode = proto.ErrorCodeBankServer_ERROR_OK_BANK
						return response, nil

					} else {
						response.ErrCode = proto.ErrorCodeBankServer_ERROR_INSUFFICIENT_BALANCE_BANK
						return response, nil

					}
				}
			}
			response.ErrCode = proto.ErrorCodeBankServer_ERROR_USER_DOES_NOT_EXIST_BANK
			return response, nil
		} else {
			for i := range bs.Users {
				if bs.Users[i].BankAccountNo == req.AccountNo && bs.Users[i].BankName == req.BankName && bs.Users[i].Token==req.Token{
					
					
					response.ErrCode = proto.ErrorCodeBankServer_ERROR_OK_BANK
					return response, nil

				}
			}
			response.ErrCode = proto.ErrorCodeBankServer_ERROR_USER_DOES_NOT_EXIST_BANK
			return response, nil
		}
	}
}

func main() {
	fmt.Println("Enter the bank choice  for this server")
	fmt.Println("1.SBI")
	fmt.Println("2.ICICI")
	fmt.Println("3.HDFC")
	fmt.Println("4.PNB")
	fmt.Println("5.YES")
	var choice int64
	fmt.Scanln(&choice)
	var bank_port string
	var FilePath string
	if choice == 1 {
		bank_port = ":50051"
		FilePath = "SBI.csv"
	} else if choice == 2 {
		bank_port = ":50052"
		FilePath = "ICICI.csv"
	} else if choice == 3 {
		bank_port = ":50053"
		FilePath = "HDFC.csv"
	} else if choice == 4 {
		bank_port = ":50054"
		FilePath = "PNB.csv"
	} else if choice == 5 {
		bank_port = ":50055"
		FilePath = "YES.csv"
	} else {
		fmt.Println("Invalid choice!!")
	}

	users, err := loadUsersFromFile(FilePath)
	if err != nil {
		log.Fatalf("Failed to load users: %v", err)
	}
	listener, err := net.Listen("tcp", bank_port)
	if err != nil {
		log.Fatalf("Failed to listen on %s: %v", bank_port, err)
	}

	grpcServer := grpc.NewServer()
	server := &BankServer{UserFilePath: FilePath,Users: users}
	proto.RegisterBankAndGatewayServer(grpcServer, server)
	fmt.Println("Bank Server is running on", bank_port)
	if err := grpcServer.Serve(listener); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}

}
