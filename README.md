# TCC Developer test project

## How to Run

- init .env file in directories of /backend and /frontend. The values of vars in env are in .env.example
- run `docker compose -f docker-compose-dev.yml up` 
- run script in file `script/init-db.sql` in database
- access frontend web by `http://localhost:5173`

## Extract Requirement

### Data Model

Questions
```
id int (running number)
question_text char(255)
answer_1 char(255)
answer_2 char(255)
answer_3 char(255)
answer_4 char(255)
created_at date
```

### API

#### Get All Question 

URL: GET /questions

Response: 
```
{
    "status": "ok", 
    "data": [
        {
            id: 1,
            order: 1,
            question_text: "What is this?",
            answer_options: [
                {
                    "order": 1,
                    "text": "pen"
                },
                {
                    "order": 2,
                    "text": "apple"
                },
                {
                    "order": 3,
                    "text": "pineapple"
                },
                {
                    "order": 4,
                    "text": "pencil"
                },
            ]
        }
    ]
}
```

#### Create Question

URL: POST /questions

Request Body:
```
{
    question_text: "What is this?",
    answer_options: [
        {
            "order": 1,
            "text": "pen"
        },
        {
            "order": 2,
            "text": "apple"
        },
        {
            "order": 3,
            "text": "pineapple"
        },
        {
            "order": 4,
            "text": "pencil"
        },
    ]
}
```

Response: 
```
{
    "status": "ok", 
    "data": {
        id: 1,
        question_text: "What is this?",
        answer_options: [
            {
                "order": 1,
                "text": "pen"
            },
            {
                "order": 2,
                "text": "apple"
            },
            {
                "order": 3,
                "text": "pineapple"
            },
            {
                "order": 4,
                "text": "pencil"
            },
        ]
    }
}
```

#### Delete Question

URL: DELETE /questions/:id


Response: 
```
{
    "status": "ok", 
}
```
