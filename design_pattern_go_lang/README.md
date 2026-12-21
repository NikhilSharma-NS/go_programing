Introduction 

IDE: Goland/Kinetica

## Solid Design Principles

#### Single Responsibility Principle
#### Open-Closed Principle 
#### Liskov Substitution Principle
#### Interface Segregation Principle
#### Dependency Inversion Principle


### Single Responsibility Principle

SRP states that a class that a class or modules should only
one reason to change meaning it should only one job or responsibility.


Key Consideration: 

1) Go Lang Simpilicity
2) Package Level design
3) Functions As Units of Work
4) Interfaces and Composition 

```
srp.go
single_res_prin.go
```
### Open-Closed Principle 

Should Open for extension but closed for modifications

```
ocp.go
open_close_prin.go
```
### Liskov Substitution Principle

Functions that use pointer or reference to base classes must be able to use objects of derived classes without knowing it

```
liskov_sub_prin.go
```
###  Interface Segregation Principle

Many Client Specific interfaces are better then general purpose interface

```
interface_segregation_prin_right.go
```
 ### Dependency Inversion Principal

Depend upon abstractions not concretions

 ```
 dependency_inversion_principal.go
 ```