# Competitor analysis

We compared UMS with four systems that students in Kazakhstan already know. The marks show what each system does out of the box, as far as we could see from its public description and our own use; "plugin" means it needs an extra module.

| | UMS (our project) | WSP (KBTU portal) | Platonus | Moodle | Google Classroom |
|---|---|---|---|---|---|
| What it is | Web system for one university's term | The university's own student portal | Information system used by many universities in Kazakhstan | Open-source learning platform | Free learning tool for classes |
| Enrollment with checks (seats, prerequisites, time) | Yes, on the server | Yes | Yes | Partly: enrollment, but no time conflicts | No |
| Attendance with a 30% limit | Yes, with warnings | Shows attendance | Electronic journal | Plugin | No |
| Grades by the syllabus (30 + 30 + 40, A–F) | Yes | Yes | Yes | Gradebook, set up by hand | Simple grades |
| English, Russian, Kazakh | All three, data too | Yes | Yes | Language packs | Interface only |
| Free rooms and an instructor's week | Yes | No | No | No | No |
| Med center booking | Yes | No | No | No | No |
| Check-in by a code in the lesson | Yes | No | No | Plugin | No |
| Admin panel with roles | Yes | Yes | Yes | Yes | Teachers, students and a school admin |
| Cost and access | Open, runs anywhere with Docker | Only for KBTU | Paid licence for the university | Free, needs own server | Free with a Google account |

## What we learned from them

- **WSP** has all the real data and is official, so UMS does not try to replace it: it loads the catalog, lessons and news from WSP and adds what WSP does not answer, such as "which room is free on Thursday from 14 to 16".
- **Platonus** shows that a university system in Kazakhstan must follow the credit system and work in Kazakh and Russian. We made the three languages cover the data too, not only the buttons.
- **Moodle** is strong in course content, but rules like time conflicts need plugins. In UMS the rules are part of the core and are checked on the server.
- **Google Classroom** is simple and quick to learn. We took that as a goal for the interface: a student should enroll in a few clicks, and a teacher should open a check-in code with one button.

## Where UMS is different

1. The university's rules (seats, prerequisites, time conflicts, the 30% absence limit, syllabus grades) are enforced by the server, so nobody can skip them from the browser.
2. Real WSP data together with new services: free rooms, an instructor's week, the med center and check-in by code.
3. Everything in three languages, including course titles, teachers' names and news.
