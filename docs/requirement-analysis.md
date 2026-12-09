# Requirement analysis
## Problem
Basicly that is no problem here, i just want to know how cinema app or specificly cinema backend solve problem like concurent user want to book the same seat in the same movie and teater. I just want to know how to implement concurrency to solve that problem

## Actors
The actors of this app is user and admin.
Users should be able:
- to sign up and log in
- to get the movies and their show time for a specific date.
- to reserve seats for a showtime, see the available seat, and the select the seats they want.
- to see their reservations.

Admin should be able:
- to manage movies and showtimes.
- to add, update, and delete movies.
- to see all reservations, capacity, and revenue.

## User Story
**User Story**
1. Story: as user, i want reserve a seat
   - Success if the slot is empty.
   - Fail if the seat already reserved.
   - Fail if the payment deadline missed.
2. Story: as user, i want to register a new account.
   - Success if no one has registerd with the enterd email address yet.
   - Fail if the email adress is used.
   - Fail if password less than 8 word or match the require pattern.
3. Story: as user, i want to login to the app
   - Success if the email and password correct.
   - Fail if the email and password wrong.
4. Story: as user, i want to get movies and their showtime for spesicic date
   - Success if the system show the requested movie with the spesicif date.
   - Fail if the session is expired(403)
5. Story: as user i want to see my reservations. 
   - Success if the system show user reservations
   - Fail if the session is expired(403)

**Admin Story**
1. Story: as admin i want to add, update and delete movies
   - Success if the added movie has no added before.
   - Success if the updated/deleted movies is exists.
   - Fail (add) if the movie has been added before.
   - Fail (delete/update) if the movies doesnt exists.
2. Story: as admin i want to add, update and delete showtimes for specific movie
   - Success if the showtime valid
   - Fail if the showtime beyond business hours.
3. Story: as admin i want to see all reservations, capacity and revenue
   - Success if the system show the data
   - Fail if the system doesnt show the data
