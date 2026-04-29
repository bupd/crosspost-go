document.addEventListener('DOMContentLoaded', () => {
    const form = document.getElementById('post-form');
    const textArea = document.getElementById('post-text');
    const charCounts = document.getElementById('char-counts');
    const imageInput = document.getElementById('image');
    const imagePreview = document.getElementById('image-preview');
    const platformsDiv = document.getElementById('platforms');
    const submitBtn = document.getElementById('submit-btn');
    const resultsDiv = document.getElementById('results');

    const LIMITS = {
        'Twitter/X': 280,
        'Bluesky': 300,
        'Mastodon': 500,
        'LinkedIn': 3000
    };

    let platforms = [];

    // Load platforms
    fetch('/api/platforms')
        .then(r => r.json())
        .then(data => {
            platforms = data;
            renderPlatforms();
        });

    function renderPlatforms() {
        platformsDiv.innerHTML = '';
        platforms.forEach(p => {
            const chip = document.createElement('div');
            chip.className = 'platform-chip' + (p.enabled ? '' : ' disabled');
            chip.textContent = p.name;
            chip.dataset.name = p.name;

            if (p.enabled) {
                chip.addEventListener('click', () => {
                    chip.classList.toggle('selected');
                    updateSubmitState();
                });
            }

            platformsDiv.appendChild(chip);
        });
    }

    // Character counter
    textArea.addEventListener('input', () => {
        updateCharCounts();
        updateSubmitState();
    });

    function updateCharCounts() {
        const len = textArea.value.length;
        charCounts.innerHTML = '';

        Object.entries(LIMITS).forEach(([name, limit]) => {
            const remaining = limit - len;
            let dotClass = 'dot';
            if (remaining < 0) dotClass += ' over';
            else if (remaining < limit * 0.1) dotClass += ' warning';

            const el = document.createElement('span');
            el.className = 'char-count';
            const dot = document.createElement('span');
            dot.className = dotClass;
            el.appendChild(dot);
            el.appendChild(document.createTextNode(`${name}: ${remaining}`));
            charCounts.appendChild(el);
        });
    }

    // Image preview
    imageInput.addEventListener('change', () => {
        const file = imageInput.files[0];
        if (!file) return;

        const reader = new FileReader();
        reader.onload = (e) => {
            imagePreview.innerHTML = `
                <img src="${e.target.result}" alt="Preview">
                <button type="button" class="remove-btn" onclick="removeImage()">x</button>
            `;
            imagePreview.classList.add('active');
        };
        reader.readAsDataURL(file);
    });

    window.removeImage = () => {
        imageInput.value = '';
        imagePreview.innerHTML = '';
        imagePreview.classList.remove('active');
    };

    // Submit state
    function updateSubmitState() {
        const hasText = textArea.value.trim().length > 0;
        const hasSelected = document.querySelectorAll('.platform-chip.selected').length > 0;
        submitBtn.disabled = !(hasText && hasSelected);
    }

    // Form submit
    form.addEventListener('submit', async (e) => {
        e.preventDefault();

        const selected = [...document.querySelectorAll('.platform-chip.selected')]
            .map(el => el.dataset.name);

        if (selected.length === 0 || !textArea.value.trim()) return;

        submitBtn.classList.add('loading');
        submitBtn.textContent = 'Posting...';
        resultsDiv.innerHTML = '';

        const formData = new FormData();
        formData.append('text', textArea.value);
        selected.forEach(name => formData.append('platforms', name));

        if (imageInput.files[0]) {
            formData.append('image', imageInput.files[0]);
        }

        try {
            const resp = await fetch('/api/post', { method: 'POST', body: formData });

            if (!resp.ok) {
                const err = await resp.text();
                throw new Error(err);
            }

            const results = await resp.json();
            renderResults(results);
        } catch (err) {
            resultsDiv.innerHTML = '';
            const card = document.createElement('div');
            card.className = 'result-card failure';
            const span = document.createElement('span');
            span.className = 'error-msg';
            span.textContent = 'Error: ' + err.message;
            card.appendChild(span);
            resultsDiv.appendChild(card);
        } finally {
            submitBtn.classList.remove('loading');
            submitBtn.textContent = 'Post';
        }
    });

    function renderResults(results) {
        resultsDiv.innerHTML = '';
        results.forEach(r => {
            const card = document.createElement('div');
            card.className = `result-card ${r.success ? 'success' : 'failure'}`;

            const nameSpan = document.createElement('span');
            nameSpan.className = 'platform-name';
            nameSpan.textContent = r.platform;
            card.appendChild(nameSpan);

            if (r.success && r.post_url) {
                const link = document.createElement('a');
                link.target = '_blank';
                link.textContent = 'View post';
                if (r.post_url.startsWith('https://')) {
                    link.href = r.post_url;
                }
                card.appendChild(link);
            } else if (!r.success) {
                const errSpan = document.createElement('span');
                errSpan.className = 'error-msg';
                errSpan.textContent = r.error;
                card.appendChild(errSpan);
            } else {
                const postedSpan = document.createElement('span');
                postedSpan.textContent = 'Posted!';
                card.appendChild(postedSpan);
            }

            resultsDiv.appendChild(card);
        });
    }

    // Init
    updateCharCounts();
});
