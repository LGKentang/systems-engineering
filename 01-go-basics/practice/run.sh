printf "TEST CASE 1\n"
go run . https://example.com 200
printf "\n\n"

printf "TEST CASE 2\n" 
go run . https://example.com 404
printf "\n\n" 

printf "TEST CASE 3\n" 
go run . https://this-site-does-not-exist.test 200
printf "\n\n" 

printf "TEST CASE 4\n" 
go run . https://example.com
printf "\n\n" 

printf "TEST CASE 5\n" 
go run .
printf "\n\n" 

printf "TEST CASE 6\n" 
go run . https://example.com abc
printf "\n\n" 