#include <stdio.h>
#include <stdlib.h>

int factorial(int n) {
    if (n <= 1) {
        return 1;
    }
    return n * factorial(n - 1);
}

int fibonacci(int n) {
    if (n <= 1) {
        return n;
    }
    return fibonacci(n - 1) + fibonacci(n - 2);
}

int main() {
    int num = 5;
    int fact_result = factorial(num);
    int fib_result = fibonacci(num);
    
    printf("Number: %d\n", num);
    printf("Factorial of %d = %d\n", num, fact_result);
    printf("Fibonacci of %d = %d\n", num, fib_result);
    
    // Some array operations for debugging
    int arr[] = {1, 2, 3, 4, 5};
    int sum = 0;
    
    for (int i = 0; i < 5; i++) {
        sum += arr[i];
    }
    
    printf("Array sum: %d\n", sum);
    
    return 0;
}
