# TCC Developer test project

## Extract Requirement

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
