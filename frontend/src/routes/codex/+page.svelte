<script>
  import { onMount } from 'svelte';

  let entries = [];
  let statusMessage = "Loading Codex entries...";
  let newEntry = { title: '', type: '', content: '' };
  let entryToEdit = null;

  // A Svelte "action" to detect clicks outside an element.
  function click_outside(node) {
    const handleClick = (event) => {
      if (node && !node.contains(event.target) && !event.defaultPrevented) {
        node.dispatchEvent(new CustomEvent('outclick'));
      }
    };
    document.addEventListener('click', handleClick, true);
    return {
      destroy() {
        document.removeEventListener('click', handleClick, true);
      }
    };
  }

  // This function will handle keyboard presses to close the modal.
  function handleKeydown(event) {
    if (entryToEdit && event.key === 'Escape') {
      entryToEdit = null;
    }
  }

  // Fetches all codex entries from the backend.
  async function fetchEntries() {
    try {
      statusMessage = "Loading Codex entries...";
      const response = await fetch('http://localhost:8080/api/codex');
      if (!response.ok) throw new Error('Network response was not ok.');
      
      entries = await response.json();
      if (entries.length === 0) {
        statusMessage = "No Codex entries found.";
      }
    } catch (error) {
      console.error("Failed to fetch codex:", error);
      statusMessage = "Could not connect to the backend.";
    }
  }

  // onMount runs the fetchEntries function when the page loads.
  onMount(fetchEntries);

  // Sends a request to the backend to create a new codex entry.
  async function createEntry() {
    if (newEntry.title.trim() === "" || newEntry.type.trim() === "") {
      alert("Title and Type are required.");
      return;
    }
    try {
      const response = await fetch('http://localhost:8080/api/codex', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(newEntry)
      });
      if (!response.ok) throw new Error('Failed to create entry.');
      
      newEntry = { title: '', type: '', content: '' };
      await fetchEntries();
    } catch (error) {
      console.error("Error creating codex entry:", error);
      alert("Failed to create the codex entry.");
    }
  }

  // Opens the edit modal with the selected entry's data.
  function openEditModal(entry) {
    entryToEdit = { ...entry };
  }

  // Sends a request to the backend to update an existing entry.
  async function updateEntry() {
    if (!entryToEdit) return;
    try {
      const response = await fetch(`http://localhost:8080/api/codex/${entryToEdit.id}`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(entryToEdit)
      });
      if (!response.ok) throw new Error('Failed to update entry.');
      
      entryToEdit = null;
      await fetchEntries();
    } catch (error) {
      console.error("Error updating entry:", error);
      alert("Failed to update entry.");
    }
  }

  // Sends a request to the backend to delete an entry.
  async function deleteEntry(id) {
    if (!confirm(`Are you sure you want to permanently delete this entry?`)) return;
    try {
      const response = await fetch(`http://localhost:8080/api/codex/${id}`, {
        method: 'DELETE'
      });
      if (!response.ok) throw new Error('Failed to delete entry.');
      
      if (entryToEdit && entryToEdit.id === id) {
        entryToEdit = null;
      }
      await fetchEntries();
    } catch (error) {
      console.error("Error deleting entry:", error);
      alert("Failed to delete entry.");
    }
  }
</script>

<svelte:window on:keydown={handleKeydown} />

<h1>Codex</h1>

<div class="form-container">
  <h2>Create New Entry</h2>
  <form on:submit|preventDefault={createEntry}>
    <div class="form-group">
      <label for="title">Title</label>
      <input id="title" type="text" bind:value={newEntry.title} placeholder="e.g., The Sunstone" />
    </div>
    <div class="form-group">
      <label for="type">Type</label>
      <input id="type" type="text" bind:value={newEntry.type} placeholder="e.g., Item, Place, Character" />
    </div>
    <div class="form-group">
      <label for="content">Content</label>
      <textarea id="content" bind:value={newEntry.content} rows="4"></textarea>
    </div>
    <button type="submit">Create Entry</button>
  </form>
</div>

{#if entries.length > 0}
  <div class="codex-grid">
    {#each entries as entry}
      <div class="codex-card">
        <div class="card-header">
          <h2>{entry.title}</h2>
          <span class="entry-type">{entry.type}</span>
        </div>
        <p>{entry.content}</p>
        <div class="card-actions">
          <button on:click={() => openEditModal(entry)}>Edit</button>
          <button class="delete-btn" on:click={() => deleteEntry(entry.id)}>Delete</button>
        </div>
      </div>
    {/each}
  </div>
{:else}
  <p>{statusMessage}</p>
{/if}

{#if entryToEdit}
  <div class="modal-backdrop">
    <div 
      class="modal-content" 
      role="dialog" 
      aria-modal="true"
      use:click_outside
      on:outclick={() => entryToEdit = null}
    >
      <h2>Edit Entry</h2>
      <form on:submit|preventDefault={updateEntry}>
        <div class="form-group">
          <label for="edit-title">Title</label>
          <input id="edit-title" type="text" bind:value={entryToEdit.title} />
        </div>
        <div class="form-group">
          <label for="edit-type">Type</label>
          <input id="edit-type" type="text" bind:value={entryToEdit.type} />
        </div>
        <div class="form-group">
          <label for="edit-content">Content</label>
          <textarea id="edit-content" bind:value={entryToEdit.content} rows="6"></textarea>
        </div>
        <div class="modal-actions">
          <button type="button" on:click={() => entryToEdit = null}>Cancel</button>
          <button type="submit">Save Changes</button>
        </div>
      </form>
    </div>
  </div>
{/if}

<style>
  .form-container {
    background-color: #fdfdfd;
    border: 1px solid #eee;
    border-radius: 8px;
    padding: 1.5em;
    margin-bottom: 2em;
  }
  .form-group {
    margin-bottom: 1em;
  }
  .form-group label {
    display: block;
    margin-bottom: 0.5em;
    font-weight: bold;
  }
  .form-group input,
  .form-group textarea {
    width: 100%;
    padding: 0.5em;
    border: 1px solid #ccc;
    border-radius: 4px;
    box-sizing: border-box;
  }
  .codex-grid {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(300px, 1fr));
    gap: 1.5em;
  }
  .codex-card {
    border: 1px solid #ddd;
    border-radius: 8px;
    padding: 1.5em;
    background-color: #fafafa;
    display: flex;
    flex-direction: column;
  }
  .card-header {
    display: flex;
    justify-content: space-between;
    align-items: baseline;
    border-bottom: 1px solid #eee;
    margin-bottom: 1em;
    padding-bottom: 0.5em;
  }
  .card-header h2 {
    margin: 0;
  }
  .entry-type {
    background-color: #eef;
    color: #55a;
    padding: 0.2em 0.5em;
    border-radius: 4px;
    font-size: 0.8em;
    font-weight: bold;
  }
  .codex-card p {
    flex-grow: 1;
  }
  .card-actions {
    margin-top: 1em;
    border-top: 1px solid #eee;
    padding-top: 1em;
    display: flex;
    justify-content: flex-end;
    gap: 0.5em;
  }
  .delete-btn {
    background-color: #fee;
    color: #c00;
    border: 1px solid #fcc;
    cursor: pointer;
  }
  .delete-btn:hover {
    background-color: #fdd;
  }
  .modal-backdrop {
    position: fixed;
    top: 0;
    left: 0;
    width: 100%;
    height: 100%;
    background-color: rgba(0, 0, 0, 0.5);
    display: flex;
    justify-content: center;
    align-items: center;
  }
  .modal-content {
    background-color: white;
    padding: 2em;
    border-radius: 8px;
    width: 90%;
    max-width: 500px;
  }
  .modal-actions {
    margin-top: 1.5em;
    display: flex;
    justify-content: flex-end;
    gap: 1em;
  }
</style>