# Walkthrough: Resolução do Tmux e Bash (Ctrl+l e Sessão Antiga)

## O que foi diagnosticado e corrigido

### 1. No Tmux (Conflito de painéis e restauração antiga)
* **Atalhos sem prefixo desvinculados**: Foram adicionados `unbind -n C-h`, `C-j`, `C-k` e `C-l` no [`tmux/.tmux.conf`](file:///home/gvao/.dotfiles/tmux/.tmux.conf#L52-L58). O Tmux não intercepta mais essas teclas sem prefixo.
* **Ordem do TPM & Continuum corrigida**: A barra de status foi movida para antes de `run '~/.tmux/plugins/tpm/tpm'`. O `tmux-continuum` voltou a injetar o auto-save na barra.
* **Sessão congelada removida**: A pasta `~/.local/share/tmux/resurrect/` foi limpa e a sessão zumbi (`minha sessão`) finalizada.

---

### 2. No Shell / Readline (Por que o `Ctrl+l` não limpava a tela)
* **Causa Raiz no Bash**:
  No arquivo [`bash/.inputrc`](file:///home/gvao/.dotfiles/bash/.inputrc#L6-L8), o modo de edição Vi está ativo (`set editing-mode vi`).
  Por padrão no GNU Readline, ao ativar o modo Vi, **o atalho `Ctrl+l` (`clear-screen`) é desabilitado no modo de inserção (`vi-insert`)**!
  Portanto, quando o Tmux liberou o `Ctrl+l` para passar diretamente ao terminal, o Bash recebia o sinal mas não fazia nada porque a função `clear-screen` não estava atribuída ao modo de digitação.
* **Solução aplicada no [`bash/.inputrc`](file:///home/gvao/.dotfiles/bash/.inputrc#L28-L34)**:
  ```inputrc
  # Preservar o atalho Ctrl+l para limpar a tela em modo Vi (tanto em inserção quanto em comando)
  $if mode=vi
  set keymap vi-insert
  "\C-l": clear-screen
  set keymap vi-command
  "\C-l": clear-screen
  $endif
  ```

---

## Como testar agora

Como o Readline carrega o `.inputrc` apenas no momento em que a sessão do Bash abre:

1. **Em uma nova janela/painel**:
   - Pressione `Ctrl+a` seguido de `c` para abrir uma nova janela do Tmux (ou abra um novo terminal Alacritty).
   - Digite qualquer comando e pressione `Ctrl+l`: a tela limpará na hora!

2. **Na janela atual que já estava aberta**:
   - Para aplicar na sessão atual sem precisar fechar, basta rodar:
     ```bash
     bind -f ~/.inputrc
     ```
   - E então testar o `Ctrl+l`.
