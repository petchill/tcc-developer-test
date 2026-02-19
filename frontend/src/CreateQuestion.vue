<script setup lang="ts">
import { ref } from 'vue'
import type { QuestionResponse } from './type/question';

const apiUrl = import.meta.env.VITE_API_URL

const createDefaultForm = (): QuestionResponse => ({
  question_text: '',
  answer_options: [
    {
      order: 1,
      text: '',
    },
    {
      order: 2,
      text: '',
    },
    {
      order: 3,
      text: '',
    },
    {
      order: 4,
      text: '',
    },
  ],
})

const question = ref<QuestionResponse>(createDefaultForm())
const hasError = ref({
  question: false,
  answers: [false, false, false, false],
})

const validateForm = () => {
  const isQuestionEmpty = question.value.question_text.trim() === ''
  const isAnswerEmpty = question.value.answer_options.map((option) => option.text.trim() === '')

  hasError.value = {
    question: isQuestionEmpty,
    answers: isAnswerEmpty,
  }

  return !isQuestionEmpty && !isAnswerEmpty.some(Boolean)
}

const handleCancel = () => {
  hasError.value = {
    question: false,
    answers: [false, false, false, false],
  }
  question.value = createDefaultForm()
  window.location.href = '/'
}

const handleSubmit = async () => {
  if (!validateForm()) {
    return
  }

  try {
    const url = `${apiUrl}/questions`
    await fetch(url, {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
      },
      body: JSON.stringify(question.value),
    })
    window.location.href = '/'
  } catch (error) {
    console.error(error)
  }
}
</script>

<template>
  <form class="question-form" @submit.prevent="handleSubmit">
    <table class="question-table">
      <tbody>
        <tr>
          <th><label for="question">คำถาม</label></th>
          <td><input :class="['text-input', { 'invalid-input': hasError.question }]" id="question" type="text" name="question" v-model="question.question_text"></td>
        </tr>
        <tr>
          <th><label for="answer_1">คำตอบ 1</label></th>
          <td><input :class="['text-input', { 'invalid-input': hasError.answers[0] }]" id="answer_1" type="text" name="answer_1" v-model="question.answer_options[0].text"></td>
        </tr>
        <tr>
          <th><label for="answer_2">คำตอบ 2</label></th>
          <td><input :class="['text-input', { 'invalid-input': hasError.answers[1] }]" id="answer_2" type="text" name="answer_2" v-model="question.answer_options[1].text"></td>
        </tr>
        <tr>
          <th><label for="answer_3">คำตอบ 3</label></th>
          <td><input :class="['text-input', { 'invalid-input': hasError.answers[2] }]" id="answer_3" type="text" name="answer_3" v-model="question.answer_options[2].text"></td>
        </tr>
        <tr>
          <th><label for="answer_4">คำตอบ 4</label></th>
          <td><input :class="['text-input', { 'invalid-input': hasError.answers[3] }]" id="answer_4" type="text" name="answer_4" v-model="question.answer_options[3].text"></td>
        </tr>
      </tbody>
    </table>

    <div class="form-actions">
      <button type="submit" class="btn btn-save">บันทึก</button>
      <button type="button" class="btn btn-cancel" v-on:click="handleCancel">ยกเลิก</button>
    </div>
  </form>
</template>

<style scoped>
.form-actions{
  margin-top: 16px;
  display: flex;
  gap: 8px;
}

.question-form {
  display: flex;
  flex-direction: column;
  gap: 12px;
  align-items: center;
}

.btn{
  border: 1px solid black;
  color: white;
  padding: 6px 16px;
  line-height: 1;
  cursor: pointer;
}

.text-input {
  width: 300px;
}

.invalid-input {
  border: 1px solid red;
}

.btn-save{
  background-color: #0b7ea2;
}

.btn-cancel{
  background-color: #ff0000;
}

</style>
