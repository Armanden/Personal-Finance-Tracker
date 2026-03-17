use bufio;
use fmt;
use os;
use strings;
use strconv;


export fn main() void = {
	const user = askname();
	greet(user);

	fmt::println("Welcom to Personal Finance Tracker")!;

	let balance: int = f_balance();
	fmt::println("Your Balance is", balance)!;

	let income: int = f_income();
	fmt::println("Your income is ", income)!;

	let expenses: int = f_expenses();
	fmt::println("Your expenses is ", expenses)!;

	balance = f_newbalance(balance , income, expenses);
	fmt::println("your new balance is", balance)!;
};

// Asks the user to provide their name.
fn askname() str = {
	fmt::println("Hello! Please enter your name:")!;
	const name = bufio::read_line(os::stdin)! as []u8;
	return strings::fromutf8(name)!;
};

// Greets a user by name.
fn greet(user: str) void = {
	fmt::printfln("Hello, {}!", user)!;
};

fn f_balance() int = {
	fmt::println("Enter Current Balance")!;
	const balance = strconv::stoi(
		strings::fromutf8(bufio::read_line(os::stdin)! as []u8)!
)!;
return balance;

};

fn f_income() int = {
	fmt::println("Enter income:")!;
	const income = strconv::stoi(
		strings::fromutf8(bufio::read_line(os::stdin)! as []u8)!
	)!;

	return income;
};

fn f_expenses() int = {
	fmt::printfln("Enter total expenses")!;
	const expenses = strconv::stoi(
		strings::fromutf8(bufio::read_line(os::stdin)! as []u8)!
	)!;

	return expenses;
};

fn f_newbalance(balance: int, income:int, expenses: int) int = {

	balance = balance + income - expenses; 

	return balance;
};

// should createe a initilization board where the user can enter their budgets and types of spending(might give default)
// after that can we give out and ask questions



