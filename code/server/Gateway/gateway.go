package main

import (
	"context"
	"crypto/rand"
	"encoding/csv"
	"encoding/hex"
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"strconv"
	"sync"
	"time"

	"github.com/dgrijalva/jwt-go"

	proto "Assignment_2/P3/protofiles/bank_gateway"
	pb "Assignment_2/P3/protofiles/clientgate" 

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
)

var clientSBI proto.BankAndGatewayClient
var clientICICI proto.BankAndGatewayClient
var clientHDFC proto.BankAndGatewayClient
var clientPNB proto.BankAndGatewayClient
var clientYES proto.BankAndGatewayClient

type Claims struct {
	Username string `json:"username"`
	jwt.StandardClaims
}


type GatewayServerForClient struct {
	pb.UnimplementedPaymentGatewayServer
	mu sync.Mutex
}

type BankClient struct {
	Conn   *grpc.ClientConn
	Client proto.BankAndGatewayClient
}


func LoggingInterceptor(
	ctx context.Context,
	req interface{},
	info *grpc.UnaryServerInfo,
	handler grpc.UnaryHandler,
) (interface{}, error) {
	startTime := time.Now()
	if info.FullMethod == "/PaymentGateway/CheckConnection" {
		return handler(ctx, req)
	}
	log.Printf("Received request: Method=%s, Time=%s, Request=%+v",
		info.FullMethod, startTime.Format(time.RFC3339), req)

	resp, err := handler(ctx, req)

	log.Printf("Completed request: Method=%s, Duration=%v, Error=%v",
		info.FullMethod, time.Since(startTime), status.Convert(err))

	return resp, err
}

func updateTransactionID(filePath, senderBankName, token, transactionID string) error {
	file, err := os.Open(filePath)
	if err != nil {
		return fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()

	reader := csv.NewReader(file)
	records, err := reader.ReadAll()
	if err != nil {
		return fmt.Errorf("failed to read CSV file: %w", err)
	}

	updated := false
	for _, record := range records {
		if record[0] == senderBankName && record[4] == token && record[3] == transactionID {
			newTransactionID := fmt.Sprintf("%d", atoi(record[3])+1)
			record[3] = newTransactionID
			updated = true
			break
		}
	}

	if !updated {
		return fmt.Errorf("transaction record not found")
	}

	file, err = os.Create(filePath)
	if err != nil {
		return fmt.Errorf("failed to open file for writing: %w", err)
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	if err := writer.WriteAll(records); err != nil {
		return fmt.Errorf("failed to write updated CSV file: %w", err)
	}

	return nil
}

func atoi(s string) int {
	n, err := strconv.Atoi(s)
	if err != nil {
		return 0
	}
	return n
}

func generateToken() string {
	b := make([]byte, 16)
	_, err := rand.Read(b)
	if err != nil {
		log.Fatal("Failed to generate token:", err)
	}
	return hex.EncodeToString(b) 
}
func AddEntry(user *pb.RegisterUser,newToken string) (*pb.RegisterReplyUser, error) {

	file, err := os.OpenFile("users.csv", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return &pb.RegisterReplyUser{
			ErrCode: 1000,
		}, fmt.Errorf("failed to open CSV file for writing")
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	err = writer.Write([]string{
		user.BankName, user.UserName, user.Password, "0", newToken,
	})
	if err != nil {
		return &pb.RegisterReplyUser{
			ErrCode: 1000,
		}, fmt.Errorf("failed to write to CSV")
	}

	fmt.Println("New user registered:", user.UserName)

	return &pb.RegisterReplyUser{
		ErrCode: pb.ErrorCodeClient_ERROR_OK,
		Token:   newToken,
		IsNotPanic: true,
	}, nil
}

func (s *GatewayServerForClient) CheckConnection(ctx context.Context, in *pb.Check) (*pb.Check, error) {
	return &pb.Check{Checker: true}, nil
}


func (s *GatewayServerForClient) RegisterNewUser(ctx context.Context, in *pb.RegisterUser) (*pb.RegisterReplyUser, error) {

	s.mu.Lock()
	defer s.mu.Unlock()

	file, err := os.Open("users.csv")
	if err != nil && !os.IsNotExist(err) {
		return &pb.RegisterReplyUser{
			ErrCode:  1000,
			Response: "Failed to open CSV file",
		}, nil
	}
	defer file.Close()
	reader := csv.NewReader(file)
	for {
		record, err := reader.Read()
		if err == io.EOF {
			break 
		}
		if err != nil {
			return &pb.RegisterReplyUser{
				ErrCode:  1000,
				Response: "Failed to read CSV file",
			}, nil
		}

	
		if record[1] == in.UserName {
			return &pb.RegisterReplyUser{
				ErrCode:  pb.ErrorCodeClient_ERROR_USER_ALREADY_EXISTS,
				Response: "Username already exists",
			}, nil
		}
	}
	newToken := generateToken()


	SendRequestBank := &proto.RegisterUserWithBank{}
	SendRequestBank.Name = in.Name
	SendRequestBank.BankAccountNo = in.BankAccountNo
	SendRequestBank.BankName = in.BankName
	SendRequestBank.Token=newToken
	

	ctx1 := context.Background()
	if in.BankName == "SBI" {
		defer func() {
			if r := recover(); r != nil {
				fmt.Println("Recovered from panic:", r)
			}
		}()
		resSBI, _ := clientSBI.RegisterUserBank(ctx1, SendRequestBank) 
		if resSBI == nil || resSBI.ErrCode != proto.ErrorCodeBankServer_ERROR_OK_BANK {
			Erro := &pb.RegisterReplyUser{}
			fmt.Println("SBI server failure")
			if resSBI != nil {
				Erro.ErrCode = pb.ErrorCodeClient(resSBI.ErrCode)

			} else {
				fmt.Println("NIL")
				Erro.ErrCode = 1000

			}

			Erro.Response = " SBI server failure"
			return Erro, nil
		} else {

			createEntry, err := AddEntry(in,newToken)
			if err != nil {

				Erro := &pb.RegisterReplyUser{}
				Erro.ErrCode = 1000
				Erro.Response = "Failed to add entry in users.csv"
				return Erro, nil

			} else {
				return createEntry, nil
			}

		}
	} else if in.BankName == "ICICI" {
		defer func() {
			if r := recover(); r != nil {
				fmt.Println("Recovered from panic:", r)
			}
		}()
		resICICI, _ := clientICICI.RegisterUserBank(ctx1, SendRequestBank)
		if resICICI == nil || resICICI.ErrCode != proto.ErrorCodeBankServer_ERROR_OK_BANK {
			Erro := &pb.RegisterReplyUser{}
			Erro.Response = "ICICI server failure"
			if resICICI != nil {
				Erro.ErrCode = pb.ErrorCodeClient(resICICI.ErrCode)

			} else {
				fmt.Println("NIL")
				Erro.ErrCode = 1000

			}

			Erro.Response = " ICICI server failure"
			return Erro, nil

		} else {

			createEntry, err := AddEntry(in,newToken)
			if err != nil {

				Erro := &pb.RegisterReplyUser{}
				Erro.ErrCode = 1000
				Erro.Response = "Failed to add entry in users.csv"
				return Erro, nil

			} else {
				return createEntry, nil
			}

		}

	} else if in.BankName == "HDFC" {
		defer func() {
			if r := recover(); r != nil {
				fmt.Println("Recovered from panic:", r)
			}
		}()
		resHDFC, _ := clientHDFC.RegisterUserBank(ctx1, SendRequestBank)
		if resHDFC == nil || resHDFC.ErrCode != proto.ErrorCodeBankServer_ERROR_OK_BANK {
			Erro := &pb.RegisterReplyUser{}
			Erro.Response = "HDFC server failure"
			if resHDFC != nil {
				Erro.ErrCode = pb.ErrorCodeClient(resHDFC.ErrCode)

			} else {
				fmt.Println("NIL")
				Erro.ErrCode = 1000

			}

			Erro.Response = " HDFC server failure"
			return Erro, nil
		} else {

			createEntry, err := AddEntry(in,newToken)
			if err != nil {

				Erro := &pb.RegisterReplyUser{}
				Erro.ErrCode = 1000
				return Erro, nil

			} else {
				return createEntry, nil
			}

		}

	} else if in.BankName == "PNB" {
		defer func() {
			if r := recover(); r != nil {
				fmt.Println("Recovered from panic:", r)
			}
		}()

		resPNB, _ := clientPNB.RegisterUserBank(ctx1, SendRequestBank)
		if resPNB == nil || resPNB.ErrCode != proto.ErrorCodeBankServer_ERROR_OK_BANK {
			Erro := &pb.RegisterReplyUser{}
			if resPNB != nil {
				Erro.ErrCode = pb.ErrorCodeClient(resPNB.ErrCode)

			} else {
				fmt.Println("NIL")
				Erro.ErrCode = 1000

			}

			Erro.Response = "PNB server failure"
			return Erro, nil
		} else {

			createEntry, err := AddEntry(in,newToken)
			if err != nil {

				Erro := &pb.RegisterReplyUser{}
				Erro.ErrCode = 1000
				Erro.Response = "Failed to add entry in users.csv"
				return Erro, nil

			} else {
				return createEntry, nil
			}

		}
	} else if in.BankName == "YES" {
		defer func() {
			if r := recover(); r != nil {
				fmt.Println("Recovered from panic:", r)
			}
		}()
		resYES, _ := clientYES.RegisterUserBank(ctx1, SendRequestBank)
		if resYES == nil || resYES.ErrCode != proto.ErrorCodeBankServer_ERROR_OK_BANK {
			Erro := &pb.RegisterReplyUser{}
			if resYES != nil {
				Erro.ErrCode = pb.ErrorCodeClient(resYES.ErrCode)

			} else {
				fmt.Println("NIL")
				Erro.ErrCode = 1000

			}

			Erro.Response = "YES server failure"
			return Erro, nil
		} else {

			createEntry, err := AddEntry(in,newToken)
			if err != nil {

				Erro := &pb.RegisterReplyUser{}
				Erro.Response = "Failed to add entry in users.csv"
				Erro.ErrCode = 1000
				return Erro, nil

			} else {
				return createEntry, nil
			}

		}

	} else {
		Erro := &pb.RegisterReplyUser{}
		Erro.Response = "No such bank exists"
		Erro.ErrCode = pb.ErrorCodeClient_ERROR_NO_SUCH_BANK_EXISTS
		return Erro, nil
	}

}

func (s *GatewayServerForClient) Login(ctx context.Context, req *pb.LoginUser) (*pb.ReplyLoginUser, error) {

	file, err := os.Open("users.csv")
	if err != nil {
		fmt.Println("Failed to open CSV file")
		return &pb.ReplyLoginUser{
			ErrCode:  1000,
			Response: "Failed to open CSV file",
		}, nil
	}
	defer file.Close()

	reader := csv.NewReader(file)
	for {
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			fmt.Println("Failed to read CSV file")
			return &pb.ReplyLoginUser{
				Response: "Failed to read CSV file",
				ErrCode:  1000,
			}, nil
		}

		username, password, token := record[1], record[2], record[4]
		if record[3] == "TransactionID" {
			continue
		}
		transactionID, err := strconv.ParseInt(record[3], 10, 64)
		if err != nil {
			fmt.Println("Failed to parse transaction ID")
			return &pb.ReplyLoginUser{
				ErrCode:  1000,
				Response: "Failed to parse transaction ID",
			}, nil
		}

		if username == req.Username && password == req.Password {
			return &pb.ReplyLoginUser{
				ErrCode:       pb.ErrorCodeClient_ERROR_OK,
				Token:         token,
				TransactionID: transactionID,
			}, nil
		}
	}
	fmt.Println("Invalid username or password")
	return &pb.ReplyLoginUser{
		Response: "Invalid username or password",
		ErrCode:  pb.ErrorCodeClient_ERROR_USER_DOES_NOT_EXIST,
	}, nil
}

func (s *GatewayServerForClient) Deposit(ctx context.Context, req *pb.RequestDeposit) (*pb.ReplyDeposit, error) {
	file, err := os.Open("users.csv")
	if err != nil {
		return nil, nil
	}
	defer file.Close()

	reader := csv.NewReader(file)
	records, err := reader.ReadAll()
	if err != nil {
		return nil, nil
	}

	bankClients := map[string]proto.BankAndGatewayClient{
		"SBI":   clientSBI,
		"ICICI": clientICICI,
		"HDFC":  clientHDFC,
		"PNB":   clientPNB,
		"YES":   clientYES,
	}

	for _, record := range records {
		traID, _ := strconv.ParseInt(record[3], 10, 64)
		if record[0] == req.SenderBankName && record[4] == req.Token && traID == req.TransactionID {
			senderClient, exists := bankClients[req.SenderBankName]
			if !exists {
				return &pb.ReplyDeposit{ErrCode: pb.ErrorCodeClient_ERROR_NO_SUCH_BANK_EXISTS, Response: "Sender bank not found"}, nil
			}

			depositReq := &proto.DepositWithBank{
				Amount:          req.Amount,
				AccountNo:       req.SenderAccountNo,
				BankName:        req.SenderBankName,
				TransactionType: "TRANSFER",
				AccountType:     "SENDER",
				Token: 			req.Token,	
				Commit:          false,
			}

			if req.SenderAccountNo == req.ReceiverAccountNo && req.ReceiverBankName == req.SenderBankName {
				depositReq.TransactionType = "SELF"
				depositReq.Commit = true
			}
			ctx1 := context.Background()
			defer func() {
				if r := recover(); r != nil {
					fmt.Println("Recovered from panic:", r)
				}
			}()

			resSender, _ := senderClient.DepositBank(ctx1, depositReq)
			if resSender == nil || resSender.ErrCode != proto.ErrorCodeBankServer_ERROR_OK_BANK {

				return &pb.ReplyDeposit{ErrCode: pb.ErrorCodeClient(resSender.ErrCode), Response: "Error with depositing"}, nil

			}

			if req.SenderBankName != req.ReceiverBankName || (req.SenderBankName == req.ReceiverBankName && req.SenderAccountNo != req.ReceiverAccountNo) {
				receiverClient, exists := bankClients[req.ReceiverBankName]
				if !exists {
					return &pb.ReplyDeposit{ErrCode: pb.ErrorCodeClient_ERROR_NO_SUCH_BANK_EXISTS, Response: "No such bank"}, nil
				}

				depositReq.BankName = req.ReceiverBankName
				depositReq.AccountNo = req.ReceiverAccountNo
				depositReq.AccountType = "RECEIVER"
				fmt.Println("Error!!")
			
				resReceiver, _ := receiverClient.DepositBank(ctx1, depositReq)
				fmt.Println("Here")

				if resReceiver == nil || resReceiver.ErrCode != proto.ErrorCodeBankServer_ERROR_OK_BANK {
					fmt.Println("Error!!")
					return &pb.ReplyDeposit{ErrCode: pb.ErrorCodeClient(resReceiver.ErrCode), Response: "Some error occured"}, nil
				}

				depositReq.Commit = true
				depositReq.AccountType = "SENDER"
				depositReq.BankName = req.SenderBankName
				depositReq.AccountNo = req.SenderAccountNo

				_, _ = senderClient.DepositBank(ctx1, depositReq)
				depositReq.AccountType = "RECEIVER"
				depositReq.BankName = req.ReceiverBankName
				depositReq.AccountNo = req.ReceiverAccountNo
				_, _ = receiverClient.DepositBank(ctx1, depositReq)
			}
			err = updateTransactionID("users.csv", req.SenderBankName, req.Token, strconv.FormatInt(req.TransactionID, 10))
			if err != nil {
				fmt.Println("Failed to update transaction ID:", err)
			}

			return &pb.ReplyDeposit{Response: "Transaction successful", ErrCode: pb.ErrorCodeClient_ERROR_OK,IsNotPanic: true}, nil
		} else if record[0] == req.SenderBankName && record[4] == req.Token && traID > req.TransactionID {
			return &pb.ReplyDeposit{
				Response: "Transaction already completed",
				ErrCode:  pb.ErrorCodeClient_ERROR_TRANSACTION_ALREADY_COMPLETED,
			}, nil
		}
	}

	return &pb.ReplyDeposit{
		Response: "User not found",
		ErrCode:  pb.ErrorCodeClient_ERROR_USER_DOES_NOT_EXIST,
	}, nil
}
func (s *GatewayServerForClient) Withdraw(ctx context.Context, req *pb.RequestWithdraw) (*pb.ReplyWithdraw, error) {

	file, err := os.Open("users.csv")
	if err != nil {
		return nil, nil
	}
	defer file.Close()

	reader := csv.NewReader(file)
	records, err := reader.ReadAll()
	if err != nil {
		return nil, nil
	}

	var tokenValid bool
	for _, record := range records {
		traID, _ := strconv.ParseInt(record[3], 10, 64)
		if record[0] == req.BankName && record[4] == req.Token && traID == req.TransactionID {
			tokenValid = true
			break
		} else if record[0] == req.BankName && record[4] == req.Token && traID > req.TransactionID {
			return &pb.ReplyWithdraw{
				Response: "Transaction already completed",
				ErrCode:  pb.ErrorCodeClient_ERROR_TRANSACTION_ALREADY_COMPLETED,
			}, nil
		}
	}

	if !tokenValid {
		return &pb.ReplyWithdraw{
			Response: "Invalid token",
			ErrCode:  pb.ErrorCodeClient_ERROR_INVALID_TOKEN,
		}, nil
	}

	bankClients := map[string]proto.BankAndGatewayClient{
		"SBI":   clientSBI,
		"ICICI": clientICICI,
		"HDFC":  clientHDFC,
		"PNB":   clientPNB,
		"YES":   clientYES,
	}

	client, exists := bankClients[req.BankName]
	if !exists {
		return &pb.ReplyWithdraw{ErrCode: pb.ErrorCodeClient_ERROR_NO_SUCH_BANK_EXISTS, Response: "No such bank exists"}, nil
	}

	withdrawReq := &proto.WithdrawWithBank{
		Amount:    req.Amount,
		AccountNo: req.AccountNo,
		BankName:  req.BankName,
		Token: req.Token,
	}

	ctx1 := context.Background()
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("Recovered from panic:", r)
		}
	}()

	res, _ := client.WithdrawFromBank(ctx1, withdrawReq)
	if res == nil || res.ErrCode != proto.ErrorCodeBankServer_ERROR_OK_BANK {
		return &pb.ReplyWithdraw{ErrCode: pb.ErrorCodeClient(res.ErrCode), Response: "Some error occured"}, nil
	}
	err = updateTransactionID("users.csv", req.BankName, req.Token, strconv.FormatInt(req.TransactionID, 10))
	if err != nil {
		fmt.Println("Failed to update transaction ID:", err)
	}

	return &pb.ReplyWithdraw{ErrCode: pb.ErrorCodeClient_ERROR_OK,IsNotPanic: true}, nil
}

func (s *GatewayServerForClient) Balance(ctx context.Context, req *pb.RequestBalance) (*pb.ReplyBalance, error) {

	file, err := os.Open("users.csv")
	if err != nil {
		return nil, nil
	}
	defer file.Close()

	reader := csv.NewReader(file)
	records, err := reader.ReadAll()
	if err != nil {
		return nil, nil
	}
	fmt.Println(req.AccountNo, req.BankName, req.Token, req.TransactionID)
	var tokenValid bool
	for _, record := range records {
		traID, _ := strconv.ParseInt(record[3], 10, 64)
		if record[0] == req.BankName && record[4] == req.Token && traID == req.TransactionID {
			tokenValid = true
			break
		} else if record[0] == req.BankName && record[4] == req.Token && traID > req.TransactionID {
			return &pb.ReplyBalance{
				ErrCode:  pb.ErrorCodeClient_ERROR_TRANSACTION_ALREADY_COMPLETED,
				Response: "Transaction already completed",
			}, nil
		}
	}
	response:=&pb.ReplyBalance{}

	if !tokenValid {
		return &pb.ReplyBalance{
			ErrCode:  pb.ErrorCodeClient_ERROR_INVALID_TOKEN,
			Response: "Invalid token",
		}, nil
	}

	bankClients := map[string]proto.BankAndGatewayClient{
		"SBI":   clientSBI,
		"ICICI": clientICICI,
		"HDFC":  clientHDFC,
		"PNB":   clientPNB,
		"YES":   clientYES,
	}

	client, exists := bankClients[req.BankName]
	if !exists {
		return &pb.ReplyBalance{ErrCode: pb.ErrorCodeClient_ERROR_NO_SUCH_BANK_EXISTS, Response: "No such bank"}, nil
	}

	balanceReq := &proto.BalanceWithBank{
		AccountNo: req.AccountNo,
		BankName:  req.BankName,
		Token: req.Token,
	}
	ctx1 := context.Background()
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("Recovered from panic:", r)
		}
	}()
	
	res, _:= client.BalanceCheckBank(ctx1, balanceReq)
	if res == nil || res.ErrCode != proto.ErrorCodeBankServer_ERROR_OK_BANK {
		return &pb.ReplyBalance{ErrCode: pb.ErrorCodeClient(res.ErrCode), Response: "Some error occured"}, nil
	}
	err = updateTransactionID("users.csv", req.BankName, req.Token, strconv.FormatInt(req.TransactionID, 10))
	if err != nil {
		fmt.Println("Failed to update transaction ID:", err)
	}

	response.Balance=res.Balance
	response.ErrCode=pb.ErrorCodeClient_ERROR_OK
	response.IsNotPanic=true
	fmt.Println("Response:", response.Balance, response.ErrCode)
	return response, nil
	
}

func main() {

	listener, err := net.Listen("tcp", ":7001")
	if err != nil {
		log.Fatal("Failed to listen:", err)
	}

	grpcServer := grpc.NewServer(grpc.UnaryInterceptor(LoggingInterceptor))

	pb.RegisterPaymentGatewayServer(grpcServer, &GatewayServerForClient{})
	connSBI, err := grpc.NewClient("localhost:50051", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		fmt.Println("Error connecting SBI!!")
	}
	fmt.Println("Hello")
	clientSBI = proto.NewBankAndGatewayClient(connSBI)

	connICICI, err := grpc.NewClient("localhost:50052", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		fmt.Println("Error connecting ICICI!!")
	}
	clientICICI = proto.NewBankAndGatewayClient(connICICI)

	connHDFC, err := grpc.NewClient("localhost:50053", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		fmt.Println("Error connecting HDFC!!")
	}
	clientHDFC = proto.NewBankAndGatewayClient(connHDFC)
	connPNB, err := grpc.NewClient("localhost:50054", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		fmt.Println("Error connecting SBI!!")
	}
	clientPNB = proto.NewBankAndGatewayClient(connPNB)

	connYES, err := grpc.NewClient("localhost:50055", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		fmt.Println("Error connecting SBI!!")
	}
	clientYES = proto.NewBankAndGatewayClient(connYES)
	fmt.Println("gRPC Server is running with TLS on port 7001")
	if err := grpcServer.Serve(listener); err != nil {
		log.Fatal("Failed to serve:", err)
	}
}
