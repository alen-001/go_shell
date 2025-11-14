package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"github.com/chzyer/readline"
)


var _ = fmt.Fprint
var _ = os.Stdout
var permitted =map[string]struct{}{
			"exit":{},
			"echo":{},
			"type":{},
			"pwd":{},
			"cd":{},
		}
var t Trie =Constructor()
type AutoCompleter struct{}
func (a *AutoCompleter) Do(line []rune, pos int) ([][]rune, int){
	input:=string(line)
	
	if !strings.Contains(input,"/"){
		addPathExecutables(input)
	}
	suggestions:=t.Suggestions(input)
	suggestions=append(suggestions, getFilepaths(input)...)
	if len(suggestions)==0{
		fmt.Print(string(readline.CharBell))
		return nil,0
	}
	runeSuggestions:=make([][]rune,len(suggestions))
	for i,s:=range(suggestions){
		runeSuggestions[i]=[]rune(s[len(input):]+" ")
	}
	return runeSuggestions,0
}
func addPathExecutables(prefix string){
	pathEnv:=os.Getenv("PATH")
	dirs:=strings.Split(pathEnv,":")
	for _,dir:=range(dirs){

		files,_:=os.ReadDir(dir)
		for _,f :=range(files){
			if !f.IsDir(){
				t.Insert(f.Name())
			}
		}
	}
}
func getFilepaths(input string)[]string{
	var results []string
	return results
}
//use map for O(1) lookup and struct{} for minimal memory overhead
func main() {
	//intializing autocomplete

	for word:=range(permitted){
		t.Insert(word)
	}
	rl,_:=readline.NewEx(
		&readline.Config{
			Prompt: "$ ",
			AutoComplete: &AutoCompleter{},
			InterruptPrompt: "^C",
		},
	)
	for{
		// fmt.Fprint(os.Stdout, "$ ")
		// command,err:=bufio.NewReader(os.Stdin).ReadString('\n')
		// if err!=nil{
		// 	fmt.Println("error",err)
		// }
		command, err := rl.Readline()
        if err != nil { return }
		command = strings.TrimRight(command, "\n")
		if command==""{
			continue
		}
        // fmt.Println("You typed:", command)
		split:=strings.Fields(command)
		if len(split)==0{
			continue
		}
		switch split[0]{
		case "exit":
			if len(split)<2{
				fmt.Println("error: exit needs a status code to be passed")
			}else if split[1]=="0"{
				os.Exit(0)
			}else if split[1]=="1"{
				os.Exit(1)
			}
		case "echo":
			if len(split)==1{
				fmt.Println()
				continue
			}
			args:=strings.Join(split[1:]," ")
			if split[1] == "-n" {
				fmt.Print(strings.Join(split[2:], " "))
			}else{
				fmt.Println(args)
			}
		case "type":
			if len(split)!=2{
				fmt.Println("error: type command needs exactly one argument to be passed")
			}else if _,ok:=permitted[split[1]];ok{
				fmt.Println(split[1]+" is a shell builtin")
			}else{
				if st:=findExec(split[1]);st!=""{
					fmt.Println(split[1],"is",st)
				}else{
					fmt.Println(split[1]+": not found")
				}
			}
		case "pwd":
			if len(split)>1{
				fmt.Println("pwd takes no arguments")
			}else{
				dir,err:=os.Getwd()
				if err==nil{
					fmt.Println(dir)
				}
			}
		case "cd":
			if len(split)<2{
				fmt.Println("error: please provide a path")
			}else if split[1]=="~"{
				dir,err:=os.UserHomeDir()
				if err==nil{
					os.Chdir(dir)
				}
			}else{
				err:=os.Chdir(split[1]);
				if _,ok:= err.(*os.PathError);ok{
					fmt.Println("cd: "+split[1]+": No such file or directory")
				}
			}
		// case "sugg":
		// 	fmt.Println(t.Sugesstions("e"),t.Sugesstions("echo"))
		default:
			if st:=findExec(split[0]);st!=""{
				args:=split[1:]
				cmd:=exec.Command(split[0],args...)
				cmd.Stdout=os.Stdout
				cmd.Stderr=os.Stderr
				cmd.Run()
			}else{
				fmt.Println(command+": command not found");
			}
		}
	}
}

func findExec(target string) string {
	pathEnv := os.Getenv("PATH")
	dirs:=strings.Split(pathEnv,":")
	for _,dir:=range dirs{
		path:=filepath.Join(dir,target);
		info,err:=os.Stat(path)
		if err==nil && !info.IsDir() && info.Mode()&0111!=0{
			return path
		}
	}
	//info.mode returns execute bits 
	//eg -rwxr-xr-- 
	// means rwx r-x r-- 
	//owners can read write execute group can read and execute and others can only read 
	// octal mask--> 0111 means owner group or others can execute 
	// 0100 ->owner ...0010 -->group  and so on
	//octal mask for read is 0444
	//octal mask for write is 0222
	return ""
	// filepath.WalkDir(path,func (p string,d fs.DirEntry,err error)error{
	// 	if err!=nil{
	// 		return err
	// 	}
	// 	if !d.IsDir() && d.Name()==target{
	// 		fmt.Println(p)
	// 		ans=p
	// 	}
	// 	return nil
	// })
	// return ans
}