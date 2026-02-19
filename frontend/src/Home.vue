<script setup lang="ts">
import { onMounted, ref } from 'vue'
import type { QuestionResponse } from './type/question';

const apiUrl = import.meta.env.VITE_API_URL;

const questions = ref<QuestionResponse[]>([])

const fetchQuestions = async () => {
  const url = `${apiUrl}/questions`
  try {
    const response =  await fetch(url,
      {
        method: "GET",
        headers: {
          "Content-Type": "application/json",
        },
      }
    )
    console.log("response",response)
    const resData = await response.json();
    console.log(resData)
    questions.value = resData
  } catch (error) {
    console.error(error)
  }
}

const deleteQuestion = async (id?: number) => {
  if (!id) {
    return
  }

  const url = `${apiUrl}/questions/${id}`
  try {
    await fetch(url, {
      method: 'DELETE',
      headers: {
        'Content-Type': 'application/json',
      },
    })
    await fetchQuestions()
  } catch (error) {
    console.error(error)
  }
}


onMounted(() => {
  fetchQuestions()
})

</script>

<template>
  <div class="container">
    <a class="create-btn" href="/create">
      เพิ่มข้อสอบ
    </a>
    <div>
      <form v-for="q in questions" class="question-container">
        <div class="title">
          <p class="title__text">{{ q.order }}. {{ q.question_text }}</p>
          <button type="button" class="title__delete-button" @click="deleteQuestion(q.id)">ลบ</button>
        </div>
        <div v-for="a in q.answer_options"> 
          <input type="radio" :id="`a_${q.order}_${a.order}`" :name="`q_${q.order}`" value="30">
          <label :for="`a_${q.order}_${a.order}`">{{ a.text }}</label>
        </div>
      </form>
    </div>
  </div>
</template>

<style scoped>

.create-btn{
    padding: 8px;
    border: 1px solid black;
    border-radius: 8px;
    background-color: rgb(10, 197, 57);
    color: white;
}

.container {
    text-align: left;
}

.question-container{
    margin-bottom: 16px;
  
}

.title{
  display: flex;
  align-items: center;

}

.title__text{
    margin: 8px
}

.title__delete-button{
    margin-left: 8px;
    background-color: red;
    color: white;
    padding: 4px 8px 4px 8px;
    border: black 1px solid
}

.logo {
  height: 6em;
  padding: 1.5em;
  will-change: filter;
  transition: filter 300ms;
}
.logo:hover {
  filter: drop-shadow(0 0 2em #646cffaa);
}
.logo.vue:hover {
  filter: drop-shadow(0 0 2em #42b883aa);
}
</style>
