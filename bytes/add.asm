eax = 300

// Goroutine 1
INCLUDE Irvine32.inc

.code   

main PROC

    mov eax, 100
    add eax, 200

exit
main ENDP
END main

// ------------------

// Goroutine 2
INCLUDE Irvine32.inc

.code   

main PROC

    mov eax, 300
    add eax, 200

exit
main ENDP
END main
