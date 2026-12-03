# ER diagram

The database has 24 tables in PostgreSQL. The diagram is made from [`src/internal/db/schema.sql`](../src/internal/db/schema.sql), so every table, key and link below is the real one. GitHub draws it from the text.

How to read the links: `||--o{` is one to many, `||--o|` is one to zero or one, and `|o` on the left means the link is optional (the column may be empty).

## The core of the system

A student and a course meet in **enrollment**. Attendance and the grade belong to one enrollment, so they disappear together with it, and a course or a student with enrollments cannot be deleted.

```mermaid
erDiagram
    student ||--o{ enrollment : "student_id"
    course ||--o{ enrollment : "course_code"
    enrollment ||--o{ attendance : "enrollment_id"
    enrollment ||--o| grade : "enrollment_id"
    course ||--o{ prerequisite : "course_code"
    course ||--o{ prerequisite : "required_course_code"
    instructor |o--o{ course : "instructor_id"
```

## Many-to-many links

| Bridge table | Links | Meaning |
|---|---|---|
| `enrollment` | student and course | who takes which course, with the status (Confirmed, Waitlisted, Rejected, Completed) |
| `prerequisite` | course and course | which course must be passed before another one |
| `checkin_attempt` | check-in and student | who tried the 4-digit code of a lesson |

## All tables

```mermaid
erDiagram
    instructor |o--o{ course : "instructor_id"
    course ||--o{ course_lesson : "course_code"
    instructor |o--o{ course_lesson : "instructor_id"
    course ||--o{ prerequisite : "course_code"
    course ||--o{ prerequisite : "required_course_code"
    student ||--o{ enrollment : "student_id"
    course ||--o{ enrollment : "course_code"
    student ||--o{ complaint : "student_id"
    course |o--o{ complaint : "course_code"
    enrollment ||--o{ attendance : "enrollment_id"
    enrollment ||--o| grade : "enrollment_id"
    student |o--o{ user_account : "student_id"
    instructor |o--o{ user_account : "instructor_id"
    user_account ||--o| session : "login"
    course |o--o{ news : "course_code"
    student ||--o| wsp_record : "student_id"
    wsp_record ||--o{ wsp_term : "student_id"
    wsp_term ||--o{ wsp_term_course : "student_id, term_no"
    user_account ||--o{ notification : "login"
    course ||--o{ checkin_session : "course_code"
    instructor |o--o{ checkin_session : "opened_by"
    checkin_session ||--o{ checkin_attempt : "checkin_id"
    student ||--o{ checkin_attempt : "student_id"
    med_specialist ||--o{ med_appointment : "specialist_id"
    student ||--o{ med_appointment : "student_id"
    student {
        varchar student_id PK
        varchar full_name
        varchar email UK
        int admission_year
    }
    instructor {
        int instructor_id PK
        varchar full_name
        varchar email UK
        varchar department
    }
    course {
        varchar course_code PK
        varchar title
        int credits
        int seats_total
        varchar day_of_week
        time start_time
        time end_time
        varchar room
        int instructor_id FK
    }
    course_lesson {
        int lesson_id PK
        varchar course_code FK
        varchar kind
        varchar day_of_week
        time start_time
        time end_time
        varchar room
        int instructor_id FK
        int seats_taken
        int seats_total
    }
    prerequisite {
        varchar course_code PK, FK
        varchar required_course_code PK, FK
    }
    enrollment {
        int enrollment_id PK
        varchar student_id FK
        varchar course_code FK
        smallint attempt
        date enroll_date
        varchar status
    }
    complaint {
        int complaint_id PK
        varchar student_id FK
        varchar course_code FK
        varchar subject
        text message
        varchar status
        text reply
        varchar answered_by
        timestamptz answered_at
        timestamptz created_at
    }
    attendance {
        int enrollment_id PK, FK
        date class_date PK
        boolean present
    }
    grade {
        int enrollment_id PK, FK
        numeric attestation1
        numeric attestation2
        numeric final_exam
        numeric score
        varchar letter
    }
    registrar_log {
        int log_id PK
        varchar registrar
        varchar action
        text details
        timestamptz created_at
    }
    user_account {
        varchar login PK
        text password_hash
        varchar role
        varchar student_id FK
        int instructor_id FK
        boolean is_demo
    }
    session {
        char token_hash PK
        varchar login FK, UK
        timestamptz expires_at
    }
    ended_session {
        char token_hash PK
        varchar reason
        timestamptz expires_at
    }
    news {
        int news_id PK
        varchar title
        text body
        varchar category
        boolean pinned
        varchar author
        varchar source
        varchar audience
        varchar course_code FK
        timestamptz created_at
        timestamptz updated_at
    }
    wsp_record {
        varchar student_id PK, FK
        int credits_taken
        int credits_earned
        int ects_taken
        int ects_earned
        numeric gpa
        timestamptz copied_at
    }
    wsp_term {
        varchar student_id PK, FK
        int term_no PK
        varchar term
        int credits_taken
        int credits_earned
        int ects_taken
        int ects_earned
        numeric gpa
    }
    wsp_term_course {
        varchar student_id PK, FK
        int term_no PK, FK
        int position PK
        varchar course_code
        varchar title
        int credits
        int ects
        numeric score
        varchar letter
        numeric points
        varchar mark
    }
    wsp_import {
        int import_id PK
        varchar kind
        varchar imported_by
        int lines
        int created
        int updated
        int unchanged
        int skipped
        timestamptz created_at
    }
    notification {
        int notification_id PK
        varchar login FK
        varchar kind
        jsonb params
        timestamptz created_at
        timestamptz read_at
    }
    checkin_session {
        int checkin_id PK
        varchar course_code FK
        date class_date
        varchar code
        int opened_by FK
        timestamptz opens_at
        timestamptz closes_at
    }
    checkin_attempt {
        int checkin_id PK, FK
        varchar student_id PK, FK
        int wrong
    }
    med_specialist {
        int specialist_id PK
        varchar full_name
        varchar specialty
        varchar room
        text work_days
        time start_time
        time end_time
        int slot_minutes
    }
    med_appointment {
        int appointment_id PK
        int specialist_id FK
        varchar student_id FK
        timestamptz starts_at
        text reason
        varchar status
        timestamptz created_at
    }
    translation {
        varchar source PK
        varchar lang PK
        varchar text
    }
```

## Groups of tables

| Group | Tables |
|---|---|
| Study | `student`, `instructor`, `course`, `course_lesson`, `prerequisite`, `enrollment`, `attendance`, `grade` |
| Accounts and sessions | `user_account`, `session`, `ended_session` |
| Office | `complaint`, `registrar_log`, `news`, `notification` |
| Check-in by code | `checkin_session`, `checkin_attempt` |
| Med center | `med_specialist`, `med_appointment` |
| Data from WSP | `wsp_record`, `wsp_term`, `wsp_term_course`, `wsp_import` |
| Three languages | `translation` |

Passwords are kept only as bcrypt hashes in `user_account`, and a session only as a hash of its token.
