export interface AnswerOptionResponse {
  order: number;
  text: string;
}

export interface QuestionResponse {
  id?: number;
  order?: number;
  question_text: string;
  answer_options: AnswerOptionResponse[];
}
