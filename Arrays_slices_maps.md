### Arrays

1. Array is a collection of similar data elements that are stored in contiguous memory locations.
2. Homogeneous data type.
3. Arrays are of fixed length
4. var <array_name> [<size of array>]<data type>
5. Array initialization 
    var grades [3]int = [3]int{1, 2, 4}

    OR

    grades:= [3]int{10, 20, 30}

    OR

    grades:= [...]int{10, 20, 30} - the square bracket has elipses which decides the size of the array implicitly depending upon the                             elements added in the array.

![alt text](image-8.png)

6. len() - returns length of array.
 