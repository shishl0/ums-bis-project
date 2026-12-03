# Aim and objectives

## Aim

Give the students, instructors and registrar's office of a university one web system for the whole term: enrolling in courses, attendance, grades, requests and news. The university's rules are checked on the server, and everything works in English, Russian and Kazakh.

## The problem we started from

Our main stakeholder is the **registrar's office**, which runs course enrollment every term. A student could enroll in two courses whose times overlap, because nothing compared the new course with the student's schedule. The conflict was found only after the add/drop period, and the office then had to contact the student, cancel one course and give the seat to somebody else by hand. This wastes the office's time and keeps seats from other students.

## Objectives

| # | Objective | How we check that it is reached |
|---|---|---|
| O1 | Enrollment that cannot break the rules: free seats, passed prerequisites, no time conflicts (FR-01, FR-03, BR-01) | The server refuses a wrong enrollment and says why; automatic tests cover every rule |
| O2 | Attendance with the university's limit of 30% absences | A student sees the hours left, an instructor sees who is at risk, the office gets a report |
| O3 | Grades as in the syllabus: two attestations of 30 points and a final exam of 40, letters A to F | The server counts the letter and fixes it when the grades are published |
| O4 | One system in three languages | Pages, server messages and names from the data switch between English, Russian and Kazakh |
| O5 | Search across the data | One box finds courses, instructors and news; the office finds students too |
| O6 | An admin panel with roles | The office creates, edits and deletes students, instructors, courses and accounts; students and instructors see only their own pages |
| O7 | Real data instead of made-up data | The course catalog, lessons, teachers and news are loaded from WSP, the university's portal |
| O8 | Safe by design | Passwords only as bcrypt hashes, one session per account, no passwords or keys in the code |
| O9 | Fast enough for registration week | The target is NFR-01: 95% of enrollment requests within 2 seconds when 1000 students enroll at once. Today the load test (`load_test.go`) times the busiest pages with the data of a whole faculty (3000 students, 18000 enrollments); a test with 1000 students at the same moment is the next step |
| O10 | Checked by tests | Automatic tests of the API and a browser test of every page in all three languages |

## Requirements behind the objectives

| ID | Requirement |
|---|---|
| FR-01 | Reject an enrollment if the course's time overlaps with a course the student already has this term. |
| FR-02 | Do not let an instructor teach two courses at the same time. |
| FR-03 | Show the free seats, prerequisites and instructor of a course before the student confirms the enrollment. |
| BR-01 | A student may enroll only after passing every prerequisite, and only while the course has free seats. |
| NFR-01 | 95% of enrollment requests answered within 2 seconds with 1000 students enrolling at the same time. |
| NFR-02 | At least 99.5% uptime during the registration period. |

## Who uses the system

| User | What they need |
|---|---|
| Student | Enroll without surprises, see attendance and grades, book the med center, send a complaint |
| Instructor | Rosters, attendance, grades, a check-in code for the lesson, free rooms |
| Registrar's office | Correct enrollments, reports, the admin panel, answers to complaints, news |
