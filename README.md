# Race Condition
## Overview

This project demonstarte how the race condition works using Go programming language.

This project using simulation of a ticket booking system where multiple people try to buy one ticket at the same time. This project doesn't use the synchronization mechanism like mutex, multiple goroutines would access and modify the same variable.

## Where Race Condition
Race condition happen when multiple goroutines access the same variable, at least one goroutines modify the variable, and no synchronization mechanism in the system.

## Scenario
In this project there is one ticket that wanted to buy from the multiple users at the same time. Each user would represented by a goroutine.

## Code Logic
`if ticket > 0` means all users check the ticket still available and if someone buy it `ticket = ticket -1` will run. And all of them substract the ticket variable.

## Expected Outcome
![alt text](image.png)