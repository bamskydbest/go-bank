package main 
import "fmt"
import "os"
import "strconv"
import "errors"

const accountBalance = "balane.txt"

func getBalanceeFromFile() (float64, error) {
	// data, _ := os.ReadFile(accountBalance)
	data, err := os.ReadFile(accountBalance)

	if err != nil {
		return 1000, errors.New("failed to read balance file")
	}
	balanceText := string(data)
	// balance, _ := strconv.ParseFloat(balanceText,64)
	balance, err := strconv.ParseFloat(balanceText,64)
	if err != nil {
		return 1000, errors.New("failed to parse balance")
	}

	return balance, nil
}

func writeBalanceToFile(balance float64){
	balanceText := fmt.Sprint(balance)
os.WriteFile(accountBalance,[]byte(balanceText),0644)
}
func main() {

	var accountBalance , err = getBalanceeFromFile()
	if err != nil {
		fmt.Println("Error:", err)
	}
	fmt.Println("Welcome to Go Bank! ")
	for{
	fmt.Println("What do you want to do ?")
	fmt.Println("1. Check Balance")
	fmt.Println("2. Deposit Money")
	fmt.Println("3. Withdraw Money")
	fmt.Println("4. Exit")

	var choice int 
	fmt.Print("You  Selected Option: ")
	fmt.Scan(&choice)

	// fmt.Println("You selected option:", choice)

		switch choice {
		case 1:
			fmt.Printf("Your current balance is: $%.2f\n", accountBalance)
		case 2:
			fmt.Print("Enter amount to deposit: $")
			var depositAmount float64
			fmt.Scan(&depositAmount)
			if depositAmount <= 0{
				fmt.Println("Deposit amount must be positive!")		
				// return
				continue
			}
			accountBalance += depositAmount
			fmt.Printf("Successfully deposited $%.2f. New balance is: $%.2f\n", depositAmount, accountBalance)
			writeBalanceToFile(accountBalance)
		case 3:
			fmt.Print("Enter amount to withdraw: $")
			var withdrawAmount float64
			fmt.Scan(&withdrawAmount)		
			if withdrawAmount > accountBalance{
				fmt.Println("Insufficient funds!")
			} else {
				accountBalance -= withdrawAmount
				fmt.Printf("Successfully withdrew $%.2f. New balance is: $%.2f\n", withdrawAmount, accountBalance)
				writeBalanceToFile(accountBalance)
			}	
		case 4:
			fmt.Println("Thank you for banking with us. Goodbye!")
			fmt.Println("Exiting the banking system. Have a great day!")
			return

			default:
			fmt.Println("Invalid option selected.")

		}
		// if choice == 1{
		// 	fmt.Printf("Your current balance is: $%.2f\n", accountBalance)
		// 	}else if choice == 2{
		// 		fmt.Print("Enter amount to deposit: $")
		// 		var depositAmount float64
		// 		fmt.Scan(&depositAmount)
		// 		if depositAmount <= 0{
		// 			fmt.Println("Deposit amount must be positive!")
		// 			// return
		// 			continue
		// 		}
		// 		accountBalance += depositAmount
		// 		fmt.Printf("Successfully deposited $%.2f. New balance is: $%.2f\n", depositAmount, accountBalance)
		// 		} else if choice == 3{
		// 			fmt.Print("Enter amount to withdraw: $")
		// 			var withdrawAmount float64
		// 			fmt.Scan(&withdrawAmount)
		// 			if withdrawAmount > accountBalance{
		// 				fmt.Println("Insufficient funds!")
		// 				} else {
		// 					accountBalance -= withdrawAmount
		// 					fmt.Printf("Successfully withdrew $%.2f. New balance is: $%.2f\n", withdrawAmount, accountBalance)
		// 				}
		// 				}else if choice == 4{
		// 					fmt.Println("Thank you for banking with us. Goodbye!")
		// 					// return
		// 					break
		// 					} else {
		// 						fmt.Println("Invalid option selected.")
								
		// 					}
							
							
							
							
							
						}
}