ASCII Art Web

Description
ASCII Art Web is a web-based application developed in Go that processes plain text and transforms it into stylized ASCII graphic representations. The application utilizes a server-side engine to parse banner templates and dynamically render results through a user-friendly web interface.

Project Structure

The project is organized following standard Go practices to separate logic from presentation:

ascii-art-web/
│
├── banners/            # Banner files containing ASCII character templates
├── internal/           # Private application code
│   └── ascii/          # Core logic for processing ASCII art
│       ├── parser.go       # Logic for reading and splitting banner files
│       ├── printer.go      # Logic for constructing the output string
│       ├── parser_test.go  # Unit tests for the parser
│       └── printer_test.go # Unit tests for the printer
│
├── templates/          # HTML files for the web interface
├── main.go             # Entry point: initializes the server and routes
├── go.mod              # Go module definition
└── README.md           # Project documentation


Authors:

Paul Owuor - (paowuor)

ian ochieng - (iochieng1)

Edward Odero - (edwaodero)


Usage: How to Run.

1. Prerequisites
Ensure you have Go installed (version 1.16 or higher recommended) and a terminal environment.

2. Clone the Repository
$ git clone <https://learn.zone01kisumu.ke/git/paowuor/ascii-art-web>
cd ascii-art-web

3. Run the Server
From the root directory, execute the main package:
$ go run .

4. Open in Browser
Once the server starts, navigate to the following address in your web browser:
http://localhost:8080


Implementation Details: Algorithm

1. Request Handling: The server listens for POST requests from the web form. It captures the user's string input and the selected banner style.

2. Banner Parsing: The internal/ascii/parser.go logic locates the corresponding banner file in the banners/ directory. It reads the file and splits it into a map or slice of strings, where each entry represents an 8-line tall ASCII character.

3. Mapping & Validation: The algorithm iterates through the user’s input string. It validates characters against the loaded banner map to ensure they exist within the supported ASCII range (typically space to tilde).

4. Buffer Construction: The printer.go logic builds the output. Since ASCII art is printed line-by-line, the algorithm iterates 8 times for each line of text—concatenating the corresponding horizontal slice of each character's art.

5. Response Delivery: The final string buffer is passed back to the net/http handler and injected into the HTML template for display.
