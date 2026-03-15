use bufio;
use fmt;
use os;
use strings;
use strconv;


export fn main() void = {
	const user = askname();
	greet(user);

	fmt::println("Welcom to Personal Finance Tracker")!;

	let income: int = f_income();
	fmt::println("Your income is ", income)!;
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


fn f_income() int = {
	fmt::println("Enter income:")!;
	const income = strconv::stoi(
		strings::fromutf8(bufio::read_line(os::stdin)! as []u8)!
	)!;

	return income;
};



