Snippetbox project is going to be like GitHub gists (look that up)
Going to be API based

Ch. 2
Handlers -> similar to controllers in MVC -> execute app logic and write HTTP response headers/bodies
Router -> 'servemux' in go terminology -> maps URLs to handlers
    mux := http.NewServeMux()
Web Server -> do other languages need Nginx or some other program to establish a server and listen for incoming requests? -> Go handles this

"Subtree path" ends in a slash -> routes back to original. e.g. "/view/" handler will route anything like "/view/yuh/yuhhh" back to "/view"
    This is opposed to fixed path (without a trailing slash in handler)

curl flags: 
    -d {json data}    -> send data. Don't need -X POST if you do this
    -X POST    -> specify request type
    -i --include   -> include headers in resp. Default just returns body

Pg.37 Folder structure
cmd -> app-specific code for executable applications. 
internal -> non-app-specific code. Reusable code like validation helpers, SQL db models
ui -> user-interface assets. HTML templates, CSS, images

`go mod download` -> downloads (go get's?) all packages which are required in go.mod. go.sum has "crypytographic checksums" representing these packages

`go mod tidy` cleans up your go.mod/go.sum files -> if there are no references to a specific package anymore they'll get removed from these files

Leaving off pg.95

