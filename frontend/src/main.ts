import './style.css';
import './app.css';

import { Search, GetIndexStatus, SetIndexDirectory, StartIndexing, GetIndexDirectory, OpenFile, OpenInFinder, RevealInFinder } from '../wailsjs/go/main/App';

// Global state
let searchTimeout: number | null = null;
let selectedIndex = -1;
let searchResults: any[] = [];
let contextMenu: HTMLElement | null = null;
let contextMenuTarget: any = null;

// UI Elements
const app = document.querySelector('#app')!;
let searchInput: HTMLInputElement;
let resultsContainer: HTMLElement;
let settingsPanel: HTMLElement;

// Initialize UI
function initUI() {
    app.innerHTML = `
        <div class="app-container">
            <div class="header">
                <h1 class="title">🔍 FileSearch</h1>
                <div class="search-container">
                    <input 
                        type="text" 
                        id="searchInput" 
                        class="search-input" 
                        placeholder="Search files... (Cmd+K to focus)"
                        autocomplete="off"
                    />
                    <button id="settingsBtn" class="settings-btn" title="Settings">⚙️</button>
                </div>
                <div id="statusBar" class="status-bar">
                    <span id="statusText">Initializing...</span>
                </div>
            </div>
            <div id="resultsContainer" class="results-container">
                <div class="empty-state">
                    <p>Start typing to search files</p>
                    <p class="hint">Results will appear here</p>
                </div>
            </div>
            <div id="contextMenu" class="context-menu">
                <div class="context-menu-item" data-action="open">
                    <span>📂</span> Open
                </div>
                <div class="context-menu-item" data-action="open-folder">
                    <span>📁</span> Open in Finder
                </div>
                <div class="context-menu-separator"></div>
                <div class="context-menu-item" data-action="copy-name">
                    <span>📋</span> Copy Name
                </div>
                <div class="context-menu-item" data-action="copy-path">
                    <span>📋</span> Copy Path
                </div>
                <div class="context-menu-item" data-action="copy-dir">
                    <span>📋</span> Copy Directory
                </div>
                <div class="context-menu-separator"></div>
                <div class="context-menu-item" data-action="reveal">
                    <span>👁️</span> Reveal in Finder
                </div>
            </div>
            <div id="settingsPanel" class="settings-panel hidden">
                <div class="settings-content">
                    <h2>Settings</h2>
                    <div class="setting-item">
                        <label>Index Directory:</label>
                        <input type="text" id="indexDirInput" class="setting-input" />
                        <button id="browseBtn" class="browse-btn">Browse</button>
                    </div>
                    <div class="setting-item">
                        <button id="reindexBtn" class="reindex-btn">Rebuild Index</button>
                    </div>
                    <button id="closeSettingsBtn" class="close-btn">Close</button>
                </div>
            </div>
        </div>
    `;

    // Get references
    searchInput = document.getElementById('searchInput') as HTMLInputElement;
    resultsContainer = document.getElementById('resultsContainer')!;
    settingsPanel = document.getElementById('settingsPanel')!;
    contextMenu = document.getElementById('contextMenu')!;

    // Setup event listeners
    setupEventListeners();
    
    // Load initial status
    updateStatus();
    
    // Load index directory
    loadIndexDirectory();
}

function setupEventListeners() {
    // Search input
    searchInput.addEventListener('input', handleSearch);
    searchInput.addEventListener('keydown', handleKeyDown);
    
    // Settings
    document.getElementById('settingsBtn')!.addEventListener('click', toggleSettings);
    document.getElementById('closeSettingsBtn')!.addEventListener('click', toggleSettings);
    document.getElementById('reindexBtn')!.addEventListener('click', handleReindex);
    
    // Global keyboard shortcuts
    document.addEventListener('keydown', (e) => {
        // Cmd+K or Ctrl+K to focus search
        if ((e.metaKey || e.ctrlKey) && e.key === 'k') {
            e.preventDefault();
            searchInput.focus();
        }
        // Escape to clear search or hide context menu
        if (e.key === 'Escape') {
            hideContextMenu();
            if (settingsPanel.classList.contains('hidden')) {
                searchInput.value = '';
                searchInput.focus();
                clearResults();
            } else {
                toggleSettings();
            }
        }
    });
    
    // Hide context menu when clicking outside
    document.addEventListener('click', (e) => {
        if (contextMenu && !contextMenu.contains(e.target as Node)) {
            hideContextMenu();
        }
    });
    
    // Setup context menu handlers
    setupContextMenu();
}

function handleSearch(e: Event) {
    const query = (e.target as HTMLInputElement).value.trim();
    
    if (searchTimeout) {
        clearTimeout(searchTimeout);
    }
    
    if (query.length === 0) {
        clearResults();
        return;
    }
    
    // Debounce search
    searchTimeout = window.setTimeout(() => {
        performSearch(query);
    }, 150);
}

async function performSearch(query: string) {
    try {
        const results = await Search(query, 100, 'fuzzy');
        searchResults = results;
        selectedIndex = -1;
        displayResults(results);
        updateStatus(`${results.length} results`);
    } catch (error) {
        console.error('Search error:', error);
        updateStatus('Search error');
    }
}

// Virtual scrolling constants
const ITEM_HEIGHT = 60; // Approximate height of each result item
const VISIBLE_ITEMS = 15; // Number of items to render at once
const BUFFER = 5; // Extra items to render above/below viewport

function displayResults(results: any[]) {
    if (results.length === 0) {
        resultsContainer.innerHTML = `
            <div class="empty-state">
                <p>No results found</p>
            </div>
        `;
        return;
    }
    
    // For small result sets, render all items
    if (results.length <= VISIBLE_ITEMS + BUFFER * 2) {
        renderAllResults(results);
        return;
    }
    
    // Virtual scrolling for large result sets
    renderVirtualScrolling(results);
}

function renderAllResults(results: any[]) {
    const html = results.map((result, index) => createResultHTML(result, index)).join('');
    resultsContainer.innerHTML = html;
    attachEventHandlers();
}

function renderVirtualScrolling(results: any[]) {
    // Store results for virtual scrolling
    (resultsContainer as any).__allResults = results;
    (resultsContainer as any).__scrollTop = 0;
    
    // Create container for virtual scrolling
    resultsContainer.innerHTML = `
        <div class="virtual-scroll-container" style="height: ${results.length * ITEM_HEIGHT}px; position: relative;">
            <div class="virtual-scroll-content"></div>
        </div>
    `;
    
    const scrollContainer = resultsContainer.querySelector('.virtual-scroll-container') as HTMLElement;
    const content = resultsContainer.querySelector('.virtual-scroll-content') as HTMLElement;
    
    // Initial render
    updateVirtualScroll(results, scrollContainer, content, 0);
    
    // Handle scroll events
    resultsContainer.addEventListener('scroll', () => {
        const scrollTop = resultsContainer.scrollTop;
        updateVirtualScroll(results, scrollContainer, content, scrollTop);
    });
}

function updateVirtualScroll(results: any[], _container: HTMLElement, content: HTMLElement, scrollTop: number) {
    const startIndex = Math.max(0, Math.floor(scrollTop / ITEM_HEIGHT) - BUFFER);
    const endIndex = Math.min(results.length, startIndex + VISIBLE_ITEMS + BUFFER * 2);
    
    const visibleResults = results.slice(startIndex, endIndex);
    const offsetY = startIndex * ITEM_HEIGHT;
    
    content.style.transform = `translateY(${offsetY}px)`;
    content.innerHTML = visibleResults.map((result, i) => 
        createResultHTML(result, startIndex + i)
    ).join('');
    
    attachEventHandlers();
}

function createResultHTML(result: any, index: number): string {
    const entry = result.entry;
    const icon = entry.isDir ? '📁' : getFileIcon(entry.ext);
    const path = entry.path;
    const name = entry.name;
    
    return `
        <div class="result-item ${index === selectedIndex ? 'selected' : ''}" 
             data-index="${index}"
             data-path="${escapeHtml(path)}"
             style="height: ${ITEM_HEIGHT}px;">
            <span class="result-icon">${icon}</span>
            <div class="result-content">
                <div class="result-name">${escapeHtml(name)}</div>
                <div class="result-path">${escapeHtml(path)}</div>
            </div>
            <div class="result-meta">
                ${formatSize(entry.size)} • ${formatDate(entry.modTime)}
            </div>
        </div>
    `;
}

function attachEventHandlers() {
    resultsContainer.querySelectorAll('.result-item').forEach((item) => {
        const index = parseInt((item as HTMLElement).dataset.index || '0');
        const path = (item as HTMLElement).dataset.path || '';
        
        // Left click - open file
        item.addEventListener('click', (e: Event) => {
            const mouseEvent = e as MouseEvent;
            if (mouseEvent.button === 0 && !(mouseEvent.target as HTMLElement).closest('.context-menu')) {
                if (path) {
                    openFile(path);
                }
            }
        });
        
        // Right click - show context menu
        item.addEventListener('contextmenu', (e: Event) => {
            e.preventDefault();
            const mouseEvent = e as MouseEvent;
            const result = searchResults[index];
            if (result) {
                showContextMenu(mouseEvent.clientX, mouseEvent.clientY, result);
            }
        });
        
        item.addEventListener('mouseenter', () => {
            selectedIndex = index;
            updateSelection();
        });
    });
}

function setupContextMenu() {
    if (!contextMenu) return;
    
    contextMenu.querySelectorAll('.context-menu-item').forEach((item) => {
        item.addEventListener('click', () => {
            const action = (item as HTMLElement).dataset.action;
            if (action && contextMenuTarget) {
                handleContextMenuAction(action, contextMenuTarget);
            }
            hideContextMenu();
        });
    });
}

function showContextMenu(x: number, y: number, result: any) {
    if (!contextMenu) return;
    
    contextMenuTarget = result;
    contextMenu.style.display = 'block';
    contextMenu.style.left = `${x}px`;
    contextMenu.style.top = `${y}px`;
    
    // Adjust position if menu goes off screen
    const rect = contextMenu.getBoundingClientRect();
    if (rect.right > window.innerWidth) {
        contextMenu.style.left = `${window.innerWidth - rect.width - 10}px`;
    }
    if (rect.bottom > window.innerHeight) {
        contextMenu.style.top = `${window.innerHeight - rect.height - 10}px`;
    }
}

function hideContextMenu() {
    if (contextMenu) {
        contextMenu.style.display = 'none';
    }
    contextMenuTarget = null;
}

async function handleContextMenuAction(action: string, result: any) {
    const entry = result.entry;
    const path = entry.path;
    
    switch (action) {
        case 'open':
            await openFile(path);
            break;
        case 'open-folder':
            await openInFinder(path);
            break;
        case 'copy-name':
            await copyToClipboard(entry.name);
            break;
        case 'copy-path':
            await copyToClipboard(path);
            break;
        case 'copy-dir':
            const dir = path.substring(0, path.lastIndexOf('/'));
            await copyToClipboard(dir);
            break;
        case 'reveal':
            await revealInFinder(path);
            break;
    }
}

async function copyToClipboard(text: string) {
    try {
        await navigator.clipboard.writeText(text);
        updateStatus(`Copied: ${text.substring(0, 30)}...`);
    } catch (error) {
        console.error('Failed to copy:', error);
        // Fallback for older browsers
        const textarea = document.createElement('textarea');
        textarea.value = text;
        textarea.style.position = 'fixed';
        textarea.style.opacity = '0';
        document.body.appendChild(textarea);
        textarea.select();
        document.execCommand('copy');
        document.body.removeChild(textarea);
        updateStatus(`Copied: ${text.substring(0, 30)}...`);
    }
}

async function openInFinder(path: string) {
    try {
        await OpenInFinder(path);
    } catch (error) {
        console.error('Error opening in Finder:', error);
    }
}

async function revealInFinder(path: string) {
    try {
        await RevealInFinder(path);
    } catch (error) {
        console.error('Error revealing in Finder:', error);
    }
}

function handleKeyDown(e: KeyboardEvent) {
    if (e.key === 'ArrowDown') {
        e.preventDefault();
        selectedIndex = Math.min(selectedIndex + 1, searchResults.length - 1);
        updateSelection();
        scrollToSelected();
    } else if (e.key === 'ArrowUp') {
        e.preventDefault();
        selectedIndex = Math.max(selectedIndex - 1, -1);
        updateSelection();
        scrollToSelected();
    } else if (e.key === 'Enter') {
        e.preventDefault();
        if (selectedIndex >= 0 && selectedIndex < searchResults.length) {
            const result = searchResults[selectedIndex];
            openFile(result.entry.path);
        }
    }
}

function updateSelection() {
    resultsContainer.querySelectorAll('.result-item').forEach((item, index) => {
        if (index === selectedIndex) {
            item.classList.add('selected');
        } else {
            item.classList.remove('selected');
        }
    });
}

function scrollToSelected() {
    const selected = resultsContainer.querySelector(`.result-item[data-index="${selectedIndex}"]`);
    if (selected) {
        selected.scrollIntoView({ block: 'nearest', behavior: 'smooth' });
    }
}

function clearResults() {
    resultsContainer.innerHTML = `
        <div class="empty-state">
            <p>Start typing to search files</p>
            <p class="hint">Results will appear here</p>
        </div>
    `;
    searchResults = [];
    selectedIndex = -1;
}

function toggleSettings() {
    settingsPanel.classList.toggle('hidden');
    if (!settingsPanel.classList.contains('hidden')) {
        loadIndexDirectory();
    }
}

async function loadIndexDirectory() {
    try {
        const dir = await GetIndexDirectory();
        (document.getElementById('indexDirInput') as HTMLInputElement).value = dir;
    } catch (error) {
        console.error('Error loading index directory:', error);
    }
}

async function handleReindex() {
    const dirInput = document.getElementById('indexDirInput') as HTMLInputElement;
    const dir = dirInput.value.trim();
    
    if (!dir) {
        alert('Please enter a directory path');
        return;
    }
    
    try {
        await SetIndexDirectory(dir);
        updateStatus('Indexing...');
        await StartIndexing(dir);
        updateStatus('Indexing complete');
        toggleSettings();
    } catch (error) {
        console.error('Reindex error:', error);
        updateStatus('Indexing failed');
    }
}

async function updateStatus(message?: string) {
    try {
        if (message) {
            (document.getElementById('statusText') as HTMLElement).textContent = message;
            return;
        }
        const status = await GetIndexStatus();
        const text = status.indexing 
            ? `Indexing... (${status.count} files)` 
            : `Indexed ${status.count} files`;
        (document.getElementById('statusText') as HTMLElement).textContent = text;
    } catch (error) {
        console.error('Status update error:', error);
    }
}

async function openFile(path: string) {
    try {
        await OpenFile(path);
    } catch (error) {
        console.error('Error opening file:', error);
    }
}

function getFileIcon(ext: string): string {
    const icons: { [key: string]: string } = {
        '.go': '🔵', '.js': '🟨', '.ts': '🔷', '.py': '🐍', '.java': '☕',
        '.html': '🌐', '.css': '🎨', '.json': '📋', '.md': '📝', '.txt': '📄',
        '.pdf': '📕', '.doc': '📘', '.docx': '📘', '.xls': '📊', '.xlsx': '📊',
        '.mp4': '🎬', '.mp3': '🎵', '.jpg': '🖼️', '.png': '🖼️', '.gif': '🖼️',
        '.zip': '📦', '.tar': '📦', '.gz': '📦',
    };
    return icons[ext.toLowerCase()] || '📄';
}

function formatSize(bytes: number): string {
    if (bytes === 0) return '0 B';
    const k = 1024;
    const sizes = ['B', 'KB', 'MB', 'GB'];
    const i = Math.floor(Math.log(bytes) / Math.log(k));
    return Math.round(bytes / Math.pow(k, i) * 100) / 100 + ' ' + sizes[i];
}

function formatDate(dateStr: string): string {
    const date = new Date(dateStr);
    return date.toLocaleDateString();
}

function escapeHtml(text: string): string {
    const div = document.createElement('div');
    div.textContent = text;
    return div.innerHTML;
}

// Initialize on load
initUI();

// Poll status updates
setInterval(updateStatus, 2000);
