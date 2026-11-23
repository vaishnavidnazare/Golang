### Operators
- Used for mahematical operations.
- a + b - here a and b are operands and + is the operator.

1. Comparison operators
- a == b -> if both are equal then it gives true or else false.

Different comparison operators in Go are 

    1. '=='
    2. '!='
    3. '<'
    4. '<='
    5. '>'
    6. '>='

2. Arthmetic Operators
- addition, subtraction, etc....

Different arthmetic operators in go lang 

    1. '+' addition  : 2+3 = 5 (also used for strings)
    2. '-' subtraction : 4-1 = 3
    3. '*' multiplication : 2*3 = 6
    4. '/' division : 6/2 = 3
    5. '%' modulus :  24%2 = 0 , 24%7 = 3 (returns the remainder when left operand is divided by right operand)
    6. '++' increment : 2++ = 3 (unary operator)
    7. '--' decrement : 2-- = 1 (unary operator)

3. Logical Operators

Different Logical operators in golang 

    1. '&&' logical and
    2. '||' logical OR
    3. '!' logical not (unary opearator)  (reverses the result)

4. Assignment operators

Different assignment opeartors
 
    1. '=' assign
    2. '+=' add and assign
    3. '-=' subtract and assign
    4. '*=' multiply and assign
    5. '/=' divide and assign quotient
    6. '%=' divide and assign modulus

5. Bitwise Operators

Different Bitwise operators

    1. '&' bitwise AND
    2. '|' bitwise OR
    3. '^' bitwise XOR (1 if both bits same and 0 when different)
    4. '>>' right shift
    5. '<<' left shift

### Control Flow

1. if-else :

    if condition {
        // executes when condition is true
    } else if {
        // executes when condition 1  is false and condition 2 is true
    } else {
        // when none of above conditions are true
    }

    [the else should start where if ends, or else we get syntax error ]


2. Switch statement :

    switch expression {

        case value_1:
            //execute when expression equals to value_1

        case value_2:
            //execute when expression equals to value_2

        default: 
            // execute when no match is found

    }

    OR below format can also be used

    switch {

        case expression:
            //execute when expression is true 

        case expression:
            //execute when expression is true

        default: 
            // execute when no match is found

    }

- when one is matched , it breaks the switch.
- The fallthrough keyword is used in switch-case to force the execution flow to fall through the successive case block.


3. Looping :

    for initialization; condition; post {
        //statements
    }


- initialization and post are optional . 
- the break statement ends the loop immediately when it is encountered.
- the continue statement skips the current iteration of loop and continues with the next iteration.

