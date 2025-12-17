# Prompt-Powered Kickstart: Building a Beginner’s Toolkit for Go (Golang)

## 1. Title & Objective
Technology: Go (Golang)

Why Go?
Go is simple, fast, and ideal for backend and web applications. It is different from Python, Java, and JavaScript, making it a good learning choice.

End Goal:
Build a beginner-friendly task reminder web application with a graphical interface.



## 2. Quick Summary of the Technology
Go is an open-source programming language developed by Google, designed for efficiency and simplicity.

**Where it’s used:**
- Web servers
- APIs
- Cloud services

**Real-world example:**
Companies like Google and Uber use Go in production systems.


## 3. System Requirements
- OS: Windows / Linux / macOS
- Editor: VS Code
- Tools: Go 1.20+
- Browser: Chrome / Edge


## 4. Installation & Setup Instructions
1. Download Go from https://go.dev/dl/
2. Verify installation:
```bash
go version


## 5. Minimal Working Example

### What the Example Does
This project is a simple web-based **Personal Task Reminder App** built with Go. It starts a local web server and displays a basic page where a user can view a welcome message for the Task Reminder application.

The goal of this example is to demonstrate:

- How to create a simple Go web server
- How to serve content on localhost
- How Go can be used for backend web development

### Minimal Working Code (`main.go`)
```go
package main

import (
    "fmt"
    "net/http"
)

func main() {
    // Handle requests to the root URL "/"
    http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
        // Send text response to the browser
        fmt.Fprintln(w, "Welcome to the Personal Task Reminder App!")
    })

    // Print message to terminal
    fmt.Println("Server running at http://localhost:8080")

    // Start the web server on port 8080
    http.ListenAndServe(":8080", nil)
}

###Expected Output

Terminal Output:

Server running at http://localhost:8080


Browser Output (http://localhost:8080
):

Welcome to the Personal Task Reminder App!


## 6. AI Prompt Journal
This project was developed using Generative AI prompts via [ai.moringaschool.com](https://ai.moringaschool.com) to guide learning and problem-solving.

### Prompt 1
**Prompt used:**  
"Explain what the Go programming language is in simple terms for a beginner."

**AI response summary:**  
The AI explained Go as a fast, simple language designed for backend systems and web servers.

**Evaluation:**  
⭐ Very helpful — it helped me understand why Go is suitable for backend and web applications.

---

### Prompt 2
**Prompt used:**  
"Give me a step-by-step guide to create a simple Hello World web server in Go."

**AI response summary:**  
The AI provided steps to create `main.go`, use `net/http`, and run the server locally.

**Evaluation:**  
⭐ Extremely helpful — this formed the foundation of my project.

---

### Prompt 3
**Prompt used:**  
"How do I fix Git merge conflicts for beginners?"

**AI response summary:**  
The AI explained conflict markers and guided me on resolving them safely.

**Evaluation:**  
⭐ Very useful — helped me complete GitHub submission successfully.

---

**Reflection on AI Usage:**  
Using AI significantly improved my learning speed, helped me debug errors, and gave me confidence as a beginner working with a new technology.

---

## 7. Common Issues & Fixes

### Issue 1
**Error:**  
`git : The term 'git' is not recognized`

**Cause:**  
Git was not installed or not added to PATH.

**Fix:**  
Installed Git for Windows and restarted the terminal.  
🔗 Reference: [Git Downloads](https://git-scm.com/downloads)

---

### Issue 2
**Error:**  
`refusing to merge unrelated histories`

**Cause:**  
Local repository and GitHub repository had different commit histories.

**Fix:**  
```bash
git pull origin main --allow-unrelated-histories


### Issue 3
**Error:**  
Merge conflicts in `main.go` and `README.md`

**Cause:**  
Same files existed locally and on GitHub.

**Fix:**  
Manually edited the files, removed conflict markers, then ran:

```bash
git add .
git commit -m "Resolved merge conflicts"


## 8. References

- [Go Official Documentation](https://go.dev/doc/)
- [Go `net/http` Package](https://pkg.go.dev/net/http)
- [Git Official Documentation](https://git-scm.com/docs)
- [Stack Overflow (Git conflicts)](https://stackoverflow.com)
- [Moringa School AI Platform](https://ai.moringaschool.com)
