# SWOT analysis

| | Helpful | Harmful |
|---|---|---|
| **Inside the project** | **Strengths** | **Weaknesses** |
| | The university's rules are checked on the server: seats, prerequisites, time conflicts, the 30% absence limit, grades by the syllabus | WSP data comes one way, from exported files; there is no live connection |
| | Real data from WSP: the course catalog, 2385 lessons, teachers and news | Translations of names were made by machine and still need a check by a person |
| | Three languages for pages, messages and data | One term and a small team: no mobile app, no payments, no timetable builder |
| | Services that WSP does not have: free rooms, an instructor's week, med center booking, check-in by code | One demo server without backups or monitoring |
| | Hundreds of automatic tests and a browser test of every page; bcrypt, one session per account, no secrets in the code | Not tried by real students yet; there is only a plan for a usability test (SUS) |
| **Outside the project** | **Opportunities** | **Threats** |
| | An official WSP interface would make the data live | The university already has WSP, and many universities use Platonus: replacing them is hard |
| | A mobile version and notifications by Telegram or e-mail | Personal data law: real grades and IDs need strict protection |
| | Analytics for the dean's office: students at risk from attendance and grades | A change in the WSP export format can break the import |
| | Other faculties and universities with the same credit system | Attacks on a public server: password guessing, stolen sessions |
| | The med center and free rooms as small services of their own | Peak load in registration week |

## What we do about it

| Point | Action |
|---|---|
| Weakness: machine translations | The office fills in or fixes names on the Translations tab of the admin panel |
| Weakness: no real users yet | Run the SUS questionnaire from the test report with a group of students |
| Threat: personal data | Real grades and passwords never go to the repository or the demo server; only the catalog and news do |
| Threat: attacks | Passwords only as bcrypt hashes, sessions in `HttpOnly` cookies, one session per account, rules checked on the server |
| Threat: peak load | Indexes, fewer queries and a load test of enrollment (NFR-01) |
| Opportunity: analytics | The attendance and grade reports are the first step |
