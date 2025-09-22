<script>
  import { onMount } from 'svelte';

  let chapters = [];
  let statusMessage = "Loading chapters...";
  let selectedChapter = null;
  let chapterContent = "";
  let saveStatus = "";
  let newChapterName = "";

  async function fetchChapters() {
    try {
      statusMessage = "Loading chapters...";
      const response = await fetch('http://localhost:8080/api/chapters');
      if (!response.ok) throw new Error('Network response was not ok.');
      
      chapters = await response.json();
      if (chapters.length === 0) {
        statusMessage = "No chapters found.";
      }
    } catch (error) {
      console.error("Failed to fetch chapters:", error);
      statusMessage = "Could not connect to the backend.";
    }
  }

  onMount(fetchChapters);

  async function selectChapter(fileName) {
    selectedChapter = fileName;
    chapterContent = "Loading content...";
    saveStatus = "";
    try {
      const response = await fetch(`http://localhost:8080/api/chapters/${fileName}`);
      if (!response.ok) throw new Error('Chapter could not be fetched.');
      chapterContent = await response.text();
    } catch (error) {
      console.error("Failed to fetch chapter content:", error);
      chapterContent = "Error: Could not load chapter content.";
    }
  }

  async function saveChapter() {
    if (selectedChapter === null) return;
    saveStatus = "Saving...";
    try {
      const response = await fetch(`http://localhost:8080/api/chapters/${selectedChapter}`, {
        method: 'POST',
        headers: { 'Content-Type': 'text/plain' },
        body: chapterContent,
      });
      if (!response.ok) throw new Error('Save failed.');
      saveStatus = "Saved successfully!";
      setTimeout(() => { saveStatus = "" }, 3000);
    } catch (error) {
      console.error("Error saving chapter:", error);
      saveStatus = "Error: Could not save chapter.";
    }
  }

  async function createChapter() {
    if (newChapterName.trim() === "") {
      alert("Please enter a chapter name.");
      return;
    }
    let finalName = newChapterName.endsWith('.md') ? newChapterName : `${newChapterName}.md`;

    try {
      const response = await fetch('http://localhost:8080/api/chapters', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ name: finalName }),
      });
      if (!response.ok) throw new Error('Failed to create chapter.');
      
      newChapterName = "";
      await fetchChapters();
    } catch (error) {
      console.error("Error creating chapter:", error);
      alert("Failed to create chapter.");
    }
  }

  // New: This function runs when a delete button is clicked.
  async function deleteChapter(fileName) {
    // Show a confirmation dialog before proceeding.
    if (!confirm(`Are you sure you want to permanently delete "${fileName}"?`)) {
      return; // If user clicks "Cancel", stop the function.
    }

    try {
      const response = await fetch(`http://localhost:8080/api/chapters/${fileName}`, {
        method: 'DELETE', // The new HTTP method for deleting
      });

      if (!response.ok) throw new Error('Failed to delete chapter.');
      
      // If the deleted chapter was the one we were viewing, clear the editor.
      if (selectedChapter === fileName) {
        selectedChapter = null;
        chapterContent = "";
      }

      // Refresh the chapter list to remove the deleted one.
      await fetchChapters();

    } catch (error) {
      console.error("Error deleting chapter:", error);
      alert("Failed to delete chapter.");
    }
  }
</script>

<main>
  <h1>SagaScribe</h1>
  <div class="container">
    <div class="sidebar">
      <h2>Manuscript</h2>
      {#if chapters.length > 0}
        <ul class="chapter-list">
          {#each chapters as chapter}
            <li>
              <button class="select-btn" on:click={() => selectChapter(chapter)}>
                {chapter}
              </button>
              <button class="delete-btn" on:click|stopPropagation={() => deleteChapter(chapter)}>
                X
              </button>
            </li>
          {/each}
        </ul>
      {:else}
        <p class="status">{statusMessage}</p>
      {/if}

      <div class="new-chapter-form">
        <input 
          type="text" 
          bind:value={newChapterName} 
          placeholder="new-chapter-name.md"
        />
        <button on:click={createChapter}>Create Chapter</button>
      </div>
    </div>

    <div class="editor-panel">
      {#if selectedChapter}
        <div class="editor-header">
          <h3>{selectedChapter}</h3>
          <div class="save-area">
            <button on:click={saveChapter}>Save Changes</button>
            <span class="save-status">{saveStatus}</span>
          </div>
        </div>
        <textarea bind:value={chapterContent}></textarea>
      {:else}
        <div class="placeholder">
          <p>Select a chapter to begin editing.</p>
        </div>
      {/if}
    </div>
  </div>
</main>

<style>
  main { font-family: sans-serif; }
  .container { display: flex; gap: 2em; }
  .sidebar { width: 250px; border-right: 1px solid #ddd; padding-right: 1em; display: flex; flex-direction: column; }
  .chapter-list { list-style-type: none; padding: 0; flex-grow: 1; }
  /* New styles for the list items to contain two buttons */
  li {
    display: flex;
    justify-content: space-between;
    align-items: center;
    gap: 0.5em;
    margin-bottom: 0.5em;
  }
  .select-btn {
    flex-grow: 1; /* Make the select button take up most of the space */
    text-align: left; background-color: #f9f9f9; border: 1px solid #eee; padding: 0.75em; border-radius: 4px; cursor: pointer;
  }
  .select-btn:hover { background-color: #e9e9e9; }
  .delete-btn {
    background-color: #fee;
    color: #c00;
    border: 1px solid #fcc;
    border-radius: 4px;
    cursor: pointer;
    font-weight: bold;
    width: 35px;
    flex-shrink: 0; /* Prevent the button from shrinking */
  }
  .delete-btn:hover { background-color: #fdd; }
  .new-chapter-form { margin-top: 1em; border-top: 1px solid #ddd; padding-top: 1em; }
  .new-chapter-form input { width: 100%; padding: 0.5em; margin-bottom: 0.5em; box-sizing: border-box; }
  .new-chapter-form button { width: 100%; padding: 0.5em; }
  .editor-panel { flex-grow: 1; }
  .editor-header { display: flex; justify-content: space-between; align-items: center; margin-bottom: 1em; }
  .save-area { display: flex; align-items: center; gap: 1em; }
  .save-status { font-size: 0.9em; color: #555; }
  textarea { width: 100%; height: 60vh; font-family: monospace; font-size: 1.1em; border: 1px solid #ccc; border-radius: 4px; padding: 0.5em; }
  .placeholder { display: flex; justify-content: center; align-items: center; height: 60vh; border: 2px dashed #ccc; border-radius: 4px; color: #999; }
</style>