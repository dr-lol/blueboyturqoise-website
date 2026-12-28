package plaid

// LinkHTML returns the HTML page for Plaid Link
func LinkHTML(linkToken, env string) string {
	return `<!DOCTYPE html>
<html>
<head>
    <meta charset="utf-8">
    <meta name="viewport" content="width=device-width, initial-scale=1">
    <title>Connect Your Bank - Finance Agent</title>
    <script src="https://cdn.plaid.com/link/v2/stable/link-initialize.js"></script>
    <style>
        * {
            box-sizing: border-box;
            margin: 0;
            padding: 0;
        }
        body {
            font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, Oxygen, Ubuntu, sans-serif;
            background: linear-gradient(135deg, #1a1a2e 0%, #16213e 100%);
            min-height: 100vh;
            display: flex;
            align-items: center;
            justify-content: center;
            color: #e4e4e7;
        }
        .container {
            background: rgba(255, 255, 255, 0.05);
            border: 1px solid rgba(255, 255, 255, 0.1);
            border-radius: 16px;
            padding: 48px;
            text-align: center;
            max-width: 400px;
            backdrop-filter: blur(10px);
        }
        h1 {
            font-size: 24px;
            margin-bottom: 16px;
            color: #fff;
        }
        p {
            color: #a1a1aa;
            margin-bottom: 32px;
            line-height: 1.6;
        }
        .btn {
            background: linear-gradient(135deg, #6366f1 0%, #8b5cf6 100%);
            color: white;
            border: none;
            padding: 16px 32px;
            font-size: 16px;
            font-weight: 600;
            border-radius: 12px;
            cursor: pointer;
            transition: all 0.2s ease;
            width: 100%;
        }
        .btn:hover {
            transform: translateY(-2px);
            box-shadow: 0 8px 24px rgba(99, 102, 241, 0.4);
        }
        .btn:disabled {
            opacity: 0.5;
            cursor: not-allowed;
            transform: none;
        }
        .status {
            margin-top: 24px;
            padding: 16px;
            border-radius: 8px;
            display: none;
        }
        .status.success {
            display: block;
            background: rgba(34, 197, 94, 0.1);
            border: 1px solid rgba(34, 197, 94, 0.3);
            color: #22c55e;
        }
        .status.error {
            display: block;
            background: rgba(239, 68, 68, 0.1);
            border: 1px solid rgba(239, 68, 68, 0.3);
            color: #ef4444;
        }
        .spinner {
            display: none;
            width: 20px;
            height: 20px;
            border: 2px solid rgba(255,255,255,0.3);
            border-top-color: white;
            border-radius: 50%;
            animation: spin 0.8s linear infinite;
            margin: 0 auto;
        }
        @keyframes spin {
            to { transform: rotate(360deg); }
        }
        .loading .spinner {
            display: inline-block;
        }
        .loading .btn-text {
            display: none;
        }
        .env-badge {
            display: inline-block;
            padding: 4px 12px;
            background: rgba(251, 191, 36, 0.1);
            border: 1px solid rgba(251, 191, 36, 0.3);
            color: #fbbf24;
            border-radius: 20px;
            font-size: 12px;
            margin-bottom: 24px;
            text-transform: uppercase;
            letter-spacing: 0.5px;
        }
        .env-badge.production {
            background: rgba(239, 68, 68, 0.1);
            border-color: rgba(239, 68, 68, 0.3);
            color: #ef4444;
        }
    </style>
</head>
<body>
    <div class="container">
        <div class="env-badge ` + env + `">` + env + ` mode</div>
        <h1>Connect Your Bank</h1>
        <p>Securely link your bank account using Plaid. Your credentials are never shared with this app.</p>
        <button id="linkBtn" class="btn" onclick="openLink()">
            <span class="btn-text">Connect Bank Account</span>
            <div class="spinner"></div>
        </button>
        <div id="status" class="status"></div>
    </div>

    <script>
        const linkToken = '` + linkToken + `';
        let linkHandler = null;

        function openLink() {
            if (linkHandler) {
                linkHandler.open();
                return;
            }

            const btn = document.getElementById('linkBtn');
            btn.classList.add('loading');
            btn.disabled = true;

            linkHandler = Plaid.create({
                token: linkToken,
                onSuccess: async (publicToken, metadata) => {
                    showStatus('Linking accounts...', 'loading');
                    try {
                        const response = await fetch('/callback', {
                            method: 'POST',
                            headers: { 'Content-Type': 'application/json' },
                            body: JSON.stringify({
                                public_token: publicToken,
                                institution: metadata.institution
                            })
                        });
                        const result = await response.json();
                        if (result.success) {
                            showStatus('Successfully linked ' + metadata.institution.name + '! You can close this window.', 'success');
                        } else {
                            showStatus('Error: ' + result.error, 'error');
                        }
                    } catch (err) {
                        showStatus('Error: ' + err.message, 'error');
                    }
                },
                onExit: (err, metadata) => {
                    btn.classList.remove('loading');
                    btn.disabled = false;
                    if (err) {
                        showStatus('Connection cancelled: ' + err.error_message, 'error');
                    }
                },
                onLoad: () => {
                    btn.classList.remove('loading');
                    btn.disabled = false;
                    linkHandler.open();
                }
            });
        }

        function showStatus(message, type) {
            const status = document.getElementById('status');
            status.textContent = message;
            status.className = 'status ' + type;
        }

        // Auto-open on page load
        setTimeout(openLink, 500);
    </script>
</body>
</html>`
}

// SuccessHTML returns the HTML for successful linking
func SuccessHTML(institutionName string, accountCount int) string {
	return `<!DOCTYPE html>
<html>
<head>
    <meta charset="utf-8">
    <title>Success - Finance Agent</title>
    <style>
        body {
            font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif;
            background: #1a1a2e;
            color: #e4e4e7;
            display: flex;
            align-items: center;
            justify-content: center;
            min-height: 100vh;
            margin: 0;
        }
        .container {
            text-align: center;
            padding: 48px;
        }
        .check {
            width: 80px;
            height: 80px;
            border-radius: 50%;
            background: rgba(34, 197, 94, 0.1);
            display: flex;
            align-items: center;
            justify-content: center;
            margin: 0 auto 24px;
            font-size: 40px;
        }
        h1 { color: #22c55e; margin-bottom: 16px; }
        p { color: #a1a1aa; }
    </style>
</head>
<body>
    <div class="container">
        <div class="check">✓</div>
        <h1>Successfully Connected!</h1>
        <p>Linked ` + institutionName + ` with accounts.</p>
        <p style="margin-top: 24px;">You can close this window and return to the terminal.</p>
    </div>
</body>
</html>`
}
