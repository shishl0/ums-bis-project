# Use-case diagram

Three kinds of people use the system, and one outside system gives it data. GitHub draws the diagram from the text below.

```mermaid
flowchart LR
    student["Student"]:::actor
    instructor["Instructor"]:::actor
    registrar["Registrar's office"]:::actor
    wsp[("WSP portal")]:::system

    subgraph ums["University Management System"]
        direction TB
        login(["Log in, one session per account"])
        language(["Switch the language: EN, RU, KK"])
        search(["Search courses, instructors, news"])
        news(["Read news and notifications"])
        enroll(["Enroll in a course"])
        checkin(["Check in to a lesson with a code"])
        progress(["See attendance, grades and transcript"])
        med(["Book a visit to the med center"])
        complain(["Send a complaint"])
        roster(["See the roster of a course"])
        attend(["Mark attendance"])
        code(["Open a check-in code"])
        grades(["Enter and publish grades"])
        rooms(["Find free rooms, see an instructor's week"])
        admin(["Manage students, instructors, courses, accounts"])
        files(["Import and export CSV files"])
        answer(["Answer complaints, publish news"])
        reports(["See reports"])
        translate(["Fill in missing translations"])
        import(["Load data from WSP"])
    end

    student --- login & language & search & news
    student --- enroll & checkin & progress & med & complain
    instructor --- login & language & search & news
    instructor --- roster & attend & code & grades & rooms
    registrar --- login & language & search & news
    registrar --- admin & files & answer & reports & translate & rooms & import
    wsp --- import

    classDef actor fill:#e8f0fe,stroke:#1a56db,stroke-width:2px
    classDef system fill:#f3f4f6,stroke:#6b7280
```

## The use cases

| Actor | Use case | What happens |
|---|---|---|
| Everybody | Log in | Student ID or e-mail and password. A new login ends the old session, and the old device is told why. |
| Everybody | Switch the language | Pages, messages of the server and names from the data change between English, Russian and Kazakh. |
| Everybody | Search | One box in the top bar finds courses, instructors and news; the office finds students too. |
| Everybody | Read news and notifications | News for everybody, for one audience or for one course; a bell with notifications. |
| Student | Enroll in a course | The server checks free seats, prerequisites and time conflicts before it saves the enrollment. |
| Student | Check in to a lesson | During the lesson the student types the 4-digit code that the instructor shows. |
| Student | See attendance, grades and transcript | Hours of absence left before the 30% limit, grades by the syllabus, the transcript with GPA. |
| Student | Book a visit to the med center | A doctor, dentist, psychologist or nurse in a free time; the visit can be cancelled before it starts. |
| Student | Send a complaint | The office sees it and must write a reply before it can mark it Resolved. |
| Instructor | See the roster, mark attendance | Students of each course; who is close to the absence limit. |
| Instructor | Open a check-in code | A code for the current lesson, open only while the lesson goes on. |
| Instructor | Enter and publish grades | Two attestations of 30 points and a final of 40; the letter is fixed when the grades are published. |
| Instructor, office | Find free rooms, see an instructor's week | From the real WSP schedule: which rooms are free at a time, where an instructor is now. |
| Office | Manage students, instructors, courses, accounts | The admin panel: create, edit and delete; a record with history cannot be deleted. |
| Office | Import and export CSV | Lists download as files for Excel; students and instructors can be added from a file after a check. |
| Office | Answer complaints, publish news, see reports | Enrollment and attendance reports; news for an audience. |
| Office | Fill in missing translations | A tab of the admin panel for names that have no Russian or Kazakh version yet. |
| Office, WSP portal | Load data from WSP | The course catalog, lessons, teachers and news come from exported WSP files; the office can also paste schedule lines and the news page on the WSP import page. |
