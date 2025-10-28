package main

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"

	protofiles "Assignment_2/P3/protofiles/clientgate" 

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

var LOGGED_IN bool = false
var TOKEN string
var TransactionID int64 = 0
var Disconnected bool = false

type QueuedRequest struct {
	ctx       context.Context
	request   interface{}                                          
	requestFn func(ctx context.Context, request interface{}) error 
}

var requestQueue []QueuedRequest
var queueMutex sync.Mutex

func enqueueRequest(ctx context.Context, request interface{}, requestFn func(ctx context.Context, request interface{}) error) {
	queueMutex.Lock()
	requestQueue = append(requestQueue, QueuedRequest{ctx, request, requestFn})
	queueMutex.Unlock()
}

func RetryRequestDeposit(depositRequest *protofiles.RequestDeposit, client protofiles.PaymentGatewayClient, ctx context.Context) {
	fmt.Println("Do you want to retry the request? (1/0)")
	var retry int
	fmt.Scanln(&retry)
	if retry == 1 {
		ctx1 := context.Background()
		depositResponse, _ := client.Deposit(ctx1, depositRequest)
		if depositResponse.ErrCode != protofiles.ErrorCodeClient_ERROR_OK {
			fmt.Printf("Error deposting amount")
			if depositResponse.ErrCode == protofiles.ErrorCodeClient_ERROR_INSUFFICIENT_BALANCE {
				fmt.Println("Insufficient balance to transfer to other account!")

			} else if depositResponse.ErrCode == protofiles.ErrorCodeClient_ERROR_INVALID_ACCOUNT {
				fmt.Println("No such account exits!")

			} else if depositResponse.ErrCode == protofiles.ErrorCodeClient_ERROR_INVALID_TOKEN {
				fmt.Println("Invalid token received!")

			}
		} else if depositResponse == nil {
		fmt.Println("Try again later")
		}  else if depositResponse.ErrCode == protofiles.ErrorCodeClient_ERROR_OK && depositResponse.IsNotPanic {
			fmt.Println("Amount deposited successfully!")
			TransactionID++
		} else {
			fmt.Println("Bank Server is down. Try again later")
			
		}
	} else {
		return
	}
}

func RetryRequestWithdraw(WithdrawRequest *protofiles.RequestWithdraw, client protofiles.PaymentGatewayClient, ctx context.Context) {
	fmt.Println("Do you want to retry the request? (1/0)")
	var retry int
	fmt.Scanln(&retry)
	if retry == 1 {
		ctx1 := context.Background()
		WithdrawResponse, _ := client.Withdraw(ctx1, WithdrawRequest)
		if WithdrawResponse.ErrCode != protofiles.ErrorCodeClient_ERROR_OK {
			fmt.Printf("Error withdrawing  amount")
			if WithdrawResponse.ErrCode == protofiles.ErrorCodeClient_ERROR_INSUFFICIENT_BALANCE {
				fmt.Println("Insufficient balance!")
			

			} else if WithdrawResponse.ErrCode == protofiles.ErrorCodeClient_ERROR_INVALID_ACCOUNT {
				fmt.Println("No such account exits!")
				

			} else if WithdrawResponse.ErrCode == protofiles.ErrorCodeClient_ERROR_INVALID_TOKEN {
				fmt.Println("Invalid token received!")
			

			}
		} else if WithdrawResponse.ErrCode == protofiles.ErrorCodeClient_ERROR_OK && WithdrawResponse.IsNotPanic {
			fmt.Println("Withdrawn successfully!")
			TransactionID++
		} else {
			fmt.Println("Bank Server is down. Try again later")
			RetryRequestWithdraw(WithdrawRequest, client, ctx)
		}
	} else {
		return
	}
}

func RetryRequestBalance(BalanceRequest *protofiles.RequestBalance, client protofiles.PaymentGatewayClient, ctx context.Context) {
	fmt.Println("Do you want to retry the request? (1/0)")
	var retry int
	fmt.Scanln(&retry)
	if retry == 1 {
		ctx1 := context.Background()
		BalanceResponse, _ := client.Balance(ctx1, BalanceRequest)
		if BalanceResponse.ErrCode != protofiles.ErrorCodeClient_ERROR_OK {
			fmt.Printf("Error fetching bank balance")
			if BalanceResponse.ErrCode == protofiles.ErrorCodeClient_ERROR_INVALID_ACCOUNT {
				fmt.Println("No such account exits!")
			

			} else if BalanceResponse.ErrCode == protofiles.ErrorCodeClient_ERROR_INVALID_TOKEN {
				fmt.Println("Invalid token received!")
			

			}
		} else if BalanceResponse.ErrCode == protofiles.ErrorCodeClient_ERROR_OK && BalanceResponse.IsNotPanic {
			fmt.Println("Panic is: ", BalanceResponse.IsNotPanic)
			fmt.Println("Error:",BalanceResponse.ErrCode)
			fmt.Println("Your bank account balance is: ", BalanceResponse.Balance)
			TransactionID++
		} else {
			fmt.Println("Bank Server is down. Try again later")
			
		}
	} else {
		return
	}
}

func processQueue() {
	queueMutex.Lock()
	defer queueMutex.Unlock()

	for len(requestQueue) > 0 {
		req := requestQueue[0] 
		requestQueue = requestQueue[1:]

		err := req.requestFn(req.ctx, req.request) 
		if err != nil {
			fmt.Println("Error processing request:", err)
		} else {
			fmt.Println("Queued request processed successfully!")
		}
	}
}

func connectGRPC() (*grpc.ClientConn, error) {
	

	conn, err := grpc.NewClient("localhost:7001", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Println("Failed to connect:", err)
		return nil, err
	}

	return conn, nil
}

func monitorConnection(client *protofiles.PaymentGatewayClient) {
	for {
		ctx,_ := context.WithTimeout(context.Background(), 2*time.Second)
	
    _, err := (*client).CheckConnection(ctx, &protofiles.Check{Checker: true})
		if err != nil {
			// Check if the error is due to a timeout
			if ctx.Err() == context.DeadlineExceeded {
				Disconnected = true
			
			} else {
				Disconnected = true
				
			}
		}  else {
			// Connection is active
			Disconnected = false
			processQueue()
		}
	}
}

func main() {
	var conn *grpc.ClientConn

	iniconn, err := connectGRPC()
	if err != nil {
		log.Fatal("Failed to connect:", err)
	} else {
		conn = iniconn
	}

	client := protofiles.NewPaymentGatewayClient(conn)
	go monitorConnection(&client)
	for {
		ctx := context.Background()
		if !LOGGED_IN {

			fmt.Println("Choose any of the following actions:")
			fmt.Println("1. Login (Already registered)")
			fmt.Println("2. Register (As a new user)")
			fmt.Println("3.Exit")
			var choice int
			fmt.Print("Enter your choice: ")
			fmt.Scan(&choice)
			if choice == 1 {
				// do something
				fmt.Print("Username: ")
				var username string
				fmt.Scanln(&username)
				var password string
				fmt.Print("Password: ")
				fmt.Scanln(&password)
				request := &protofiles.LoginUser{}
				request.Username = username
				request.Password = password
				login_resp, _ := client.Login(ctx, request)
				if login_resp == nil {
					fmt.Println("Some issue")
					continue
				}
				if login_resp.ErrCode != protofiles.ErrorCodeClient_ERROR_OK {
					if login_resp.ErrCode == protofiles.ErrorCodeClient_ERROR_USER_DOES_NOT_EXIST {
						fmt.Println("Invalid username or password")
					}
					fmt.Println("Try Again!!")
				} else {
					fmt.Println("Logged in succesfully!!")
					LOGGED_IN = true
					TOKEN = login_resp.Token
					TransactionID = login_resp.TransactionID

				}
			} else if choice == 2 {
				fmt.Print("Enter your name: ")
				var name string
				fmt.Scanln(&name)

				var account_no int64
				fmt.Print("Enter your account no: ")
				fmt.Scanln(&account_no)

				var bank_name string
				fmt.Print("Enter the bank name: ")
				fmt.Scanln(&bank_name)

				fmt.Print("Set your username: ")
				var username string
				fmt.Scanln(&username)

				var password string
				for {
					fmt.Print("Set your password: ")
					fmt.Scanln(&password)

					var conf_password string
					fmt.Print("Confirm password: ")
					fmt.Scanln(&conf_password)
					if conf_password != password {
						fmt.Println("Password mismatch! Try Again")

					} else {

						break
					}
				}
				request := &protofiles.RegisterUser{}
				request.Name = name
				request.BankAccountNo = account_no
				request.BankName = bank_name
				request.UserName = username
				request.Password = password
				fmt.Println(request.Name, request.BankName, request.Password)
				response, _ := client.RegisterNewUser(ctx, request)
				if response == nil {
					fmt.Println("some error occured")
					continue
				}
				if response.ErrCode != protofiles.ErrorCodeClient_ERROR_OK {
					fmt.Println("Error creating account!")
					if response.ErrCode == protofiles.ErrorCodeClient_ERROR_USER_ALREADY_EXISTS {
						fmt.Println("User already exists!!")
					} else if response.ErrCode== protofiles.ErrorCodeClient_ERROR_CONNECTION_INACTIVE{
						fmt.Println("Bank Server is down. Try again later")
					}
				} else if response.ErrCode == protofiles.ErrorCodeClient_ERROR_OK  && response.IsNotPanic{
					fmt.Println("Account created successfully!")
					fmt.Println("You can login now")
				} else {
					fmt.Println("Bank Server is down. Try again later")
				}

			} else if choice == 3 {
				fmt.Println("Exiting...")
				return
			} else {
				fmt.Println("Invalid choice!")
			}

		} else {
			fmt.Println("Choose any of the following actions:")
			fmt.Println("1. Deposit Amount to any account")
			fmt.Println("2. Withdraw Amount")
			fmt.Println("3. View Balance")
			fmt.Println("4.Exit")
			var choice int
			fmt.Scanln(&choice)
			if choice == 1 {
				fmt.Print("Enter the sender's bank name: ")
				var senderbankName string
				fmt.Scanln(&senderbankName)

				fmt.Print("Enter the sender's account number: ")
				var senderaccountNo int64
				fmt.Scanln(&senderaccountNo)

				fmt.Print("Enter the receiver's bank name: ")
				var receiverbankName string
				fmt.Scanln(&receiverbankName)

				fmt.Print("Enter the receiver's account number: ")
				var receiveraccountNo int64
				fmt.Scanln(&receiveraccountNo)

				fmt.Print("Enter the amount to deposit: ")
				var amount int64
				fmt.Scanln(&amount)


				depositRequest := &protofiles.RequestDeposit{
					Token:             TOKEN,
					SenderBankName:    senderbankName,
					SenderAccountNo:   senderaccountNo,
					ReceiverAccountNo: receiveraccountNo,
					ReceiverBankName:  receiverbankName,
					Amount:            amount,
					TransactionID:     TransactionID,
				}
				if Disconnected {
					fmt.Println("Added the request to Queue. Will process once connection is established")
					enqueueRequest(ctx, depositRequest, func(ctx context.Context, request interface{}) error {
						depositReq, ok := request.(*protofiles.RequestDeposit)
						if !ok {
							return fmt.Errorf("invalid request type")
						}
						_, err := client.Deposit(ctx, depositReq)
						return err
					})
					TransactionID++
					fmt.Println("Added the request to Queue. Will process once connection is established")

				} else {

					depositResponse, _ := client.Deposit(ctx, depositRequest)
					if depositResponse != nil && depositResponse.ErrCode != protofiles.ErrorCodeClient_ERROR_OK {
						fmt.Printf("Error depositing  amount")
						if depositResponse.ErrCode == protofiles.ErrorCodeClient_ERROR_INSUFFICIENT_BALANCE {
							fmt.Println("Insufficient balance to transfer to other account!")
							RetryRequestDeposit(depositRequest, client, ctx)

						} else if depositResponse.ErrCode == protofiles.ErrorCodeClient_ERROR_INVALID_ACCOUNT {
							fmt.Println("No such account exits!")
							RetryRequestDeposit(depositRequest, client, ctx)

						} else if depositResponse.ErrCode == protofiles.ErrorCodeClient_ERROR_INVALID_TOKEN {
							fmt.Println("Invalid token received!")
							RetryRequestDeposit(depositRequest, client, ctx)

						}else if depositResponse.ErrCode== protofiles.ErrorCodeClient_ERROR_CONNECTION_INACTIVE{
							fmt.Println("Bank Server is down. Try again later")
							RetryRequestDeposit(depositRequest, client, ctx)
						}
					} else if depositResponse == nil {
						RetryRequestDeposit(depositRequest, client, ctx)
					}  else if depositResponse.ErrCode == protofiles.ErrorCodeClient_ERROR_OK && depositResponse.IsNotPanic {
						fmt.Println("Amount deposited successfully!")
						TransactionID++
					} else {
						fmt.Println("Bank Server is down. Try again later")
						RetryRequestDeposit(depositRequest, client, ctx)
					}
				}
			} else if choice == 2 {
				fmt.Print("Enter the bank name: ")
				var bankName string
				fmt.Scanln(&bankName)
				fmt.Print("Enter the account number: ")
				var accountNo int64
				fmt.Scanln(&accountNo)
				fmt.Print("Enter the amount to withdraw: ")
				var amount int64
				fmt.Scanln(&amount)

				WithdrawRequest := &protofiles.RequestWithdraw{
					Token:         TOKEN,
					BankName:      bankName,
					AccountNo:     accountNo,
					Amount:        amount,
					TransactionID: TransactionID,
				}
				if Disconnected {
					fmt.Println("Added the request to Queue. Will process once connection is established")
					enqueueRequest(ctx, WithdrawRequest, func(ctx context.Context, request interface{}) error {
						Withdr, ok := request.(*protofiles.RequestWithdraw)
						if !ok {
							return fmt.Errorf("invalid request type")
						}
						_, err := client.Withdraw(ctx, Withdr)
						return err
					})

					fmt.Println("Added the request to Queue. Will process once connection is established")
					TransactionID++

				} else {

					WithdrawResponse, _ := client.Withdraw(ctx, WithdrawRequest)
					if WithdrawResponse != nil && WithdrawResponse.ErrCode != protofiles.ErrorCodeClient_ERROR_OK {
						fmt.Println("Error withdrawing  amount")
						if WithdrawResponse.ErrCode == protofiles.ErrorCodeClient_ERROR_INSUFFICIENT_BALANCE {
							fmt.Println("Insufficient balance!")
							RetryRequestWithdraw(WithdrawRequest, client, ctx)

						} else if WithdrawResponse.ErrCode == protofiles.ErrorCodeClient_ERROR_INVALID_ACCOUNT {
							fmt.Println("No such account exits!")
							RetryRequestWithdraw(WithdrawRequest, client, ctx)

						} else if WithdrawResponse.ErrCode == protofiles.ErrorCodeClient_ERROR_INVALID_TOKEN {
							fmt.Println("Invalid token received!")
							RetryRequestWithdraw(WithdrawRequest, client, ctx)

						}else if WithdrawResponse.ErrCode== protofiles.ErrorCodeClient_ERROR_CONNECTION_INACTIVE{
							fmt.Println("Bank Server is down. Try again later")
							RetryRequestWithdraw(WithdrawRequest, client, ctx)
						}
					} else if WithdrawResponse == nil {
						RetryRequestWithdraw(WithdrawRequest, client, ctx)
					}  else if WithdrawResponse.ErrCode == protofiles.ErrorCodeClient_ERROR_OK && WithdrawResponse.IsNotPanic {
						fmt.Println("Withdrawn successfully!")
						TransactionID++
					} else {
						fmt.Println("Bank Server is down. Try again later")
						RetryRequestWithdraw(WithdrawRequest, client, ctx)
					}
				}
			} else if choice == 3 {
				fmt.Print("Enter the bank name: ")
				var bankName string
				fmt.Scanln(&bankName)

				fmt.Print("Enter the account number: ")
				var accountNo int64
				fmt.Scanln(&accountNo)

				BalanceRequest := &protofiles.RequestBalance{
					Token:         TOKEN,
					BankName:      bankName,
					AccountNo:     accountNo,
					TransactionID: TransactionID,
				}
				if Disconnected {
					fmt.Println("Added the request to Queue. Will process once connection is established")
					enqueueRequest(ctx, BalanceRequest, func(ctx context.Context, request interface{}) error {
						balanceReq, ok := request.(*protofiles.RequestBalance)
						if !ok {
							return fmt.Errorf("invalid request type")
						}
						_, err := client.Balance(ctx, balanceReq)
						return err
					})

					fmt.Println("Added the request to Queue. Will process once connection is established")
					TransactionID++

				} else {

					BalanceResponse, _ := client.Balance(ctx, BalanceRequest)

					if BalanceResponse != nil && BalanceResponse.ErrCode != protofiles.ErrorCodeClient_ERROR_OK {
						fmt.Println("Error fetching bank balance")
						if BalanceResponse.ErrCode == protofiles.ErrorCodeClient_ERROR_INVALID_ACCOUNT {
							fmt.Println("No such account exits!")
							RetryRequestBalance(BalanceRequest, client, ctx)

						} else if BalanceResponse.ErrCode == protofiles.ErrorCodeClient_ERROR_INVALID_TOKEN {
							fmt.Println("Invalid token received!")
							RetryRequestBalance(BalanceRequest, client, ctx)

						}else if BalanceResponse.ErrCode== protofiles.ErrorCodeClient_ERROR_CONNECTION_INACTIVE{
							fmt.Println("Bank Server is down. Try again later")
							RetryRequestBalance(BalanceRequest, client, ctx)
						}
					} else if BalanceResponse == nil {
						RetryRequestBalance(BalanceRequest, client, ctx)
					} else if BalanceResponse.ErrCode == protofiles.ErrorCodeClient_ERROR_OK && BalanceResponse.IsNotPanic {
						fmt.Println("Your bank account balance is: ", BalanceResponse.Balance)
						TransactionID++
					} else {
						fmt.Println("Bank Server is down. Try again later")
						RetryRequestBalance(BalanceRequest, client, ctx)
					}
				}
			} else if choice==4{
				fmt.Println("Exiting...")
				return
			} else {
				fmt.Println("Invalid choice!")
			}

		}
	}
}
