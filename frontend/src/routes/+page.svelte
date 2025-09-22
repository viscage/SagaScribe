<script>
  import { onMount } from 'svelte';

  // This variable will hold the message we get from the backend.
  // It starts with a default "Loading..." message.
  let message = "Loading...";

  // onMount is a special Svelte function that runs its code
  // as soon as the page is loaded in the browser.
  onMount(async () => {
    try {
      // Use the browser's built-in 'fetch' tool to send a request
      // to our Go backend's address.
      const response = await fetch('http://localhost:8080');
      
      // Get the plain text content from the backend's response.
      const text = await response.text();

      // Update our message variable with the text we received.
      message = text;
    } catch (error) {
      // If we can't connect to the backend, show an error message.
      console.error("Failed to fetch from backend:", error);
      message = "Could not connect to the backend. Is it running?";
    }
  });
</script>

<main>
  <h1>SagaScribe</h1>
  
  <p>Message from server:</p>
  
  <div class="message-box">
    <p>{message}</p>
  </div>
</main>

<style>
  main {
    font-family: sans-serif;
    text-align: center;
    padding: 2em;
  }
  .message-box {
    border: 1px solid #ccc;
    background-color: #f4f4f4;
    padding: 1em;
    margin-top: 1em;
    border-radius: 5px;
    display: inline-block;
  }
</style>