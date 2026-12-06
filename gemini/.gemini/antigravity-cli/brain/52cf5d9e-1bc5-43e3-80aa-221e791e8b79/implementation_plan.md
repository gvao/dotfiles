# Plano de Resolução: Correção do Ctrl+l e Restauração de Sessões Antigas no Tmux

## Diagnóstico Completo do Problema

Identificamos com precisão a causa raiz de ambos os comportamentos relatados:

1. **Por que o `Ctrl+l` continua mudando de pane em vez de limpar o terminal?**
   - Na sessão anterior, o plugin `christoomey/vim-tmux-navigator` foi removido do arquivo [`tmux/.tmux.conf`](file:///home/gvao/.dotfiles/tmux/.tmux.conf#L73-L79), **mas o servidor do Tmux não foi reiniciado completamente** (`tmux kill-server`), permanecendo ativo em background.
   - O Tmux possui arquitetura cliente-servidor: editar o `.tmux.conf` ou dar `prefix + r` **não remove** bindings da tabela global (`bind -n / root table`) que já foram carregados na memória do processo do servidor.
   - Para garantir 100% que `Ctrl+l`, `Ctrl+h`, `Ctrl+j`, `Ctrl+k` nunca mais sejam interceptados pelo Tmux e sempre cheguem limpos ao shell (`clear screen` para `Ctrl+l` e `backspace` para `Ctrl+h`), precisamos:
     - Adicionar `unbind -n` explícito no `.tmux.conf` para blindar contra qualquer resquício;
     - Garantir que o comando nativo de limpar tela do shell funcione perfeitamente.

2. **Por que sempre abre com a mesma sessão antiga de muito tempo atrás com várias janelas e painéis?**
   - No [`tmux/.tmux.conf`](file:///home/gvao/.dotfiles/tmux/.tmux.conf#L88), está ativo:
     ```tmux
     set -g @continuum-restore 'on'
     ```
   - O plugin `tmux-continuum` salva o estado automaticamente injetando uma interpolação na opção `status-right`.
   - **Porém**, no seu `.tmux.conf`, a inicialização do TPM (`run '~/.tmux/plugins/tpm/tpm'`) foi colocada na linha 98, e as linhas 100-106 sobrescrevem `status-right` logo em seguida:
     ```tmux
     # Inicializa o TPM
     run '~/.tmux/plugins/tpm/tpm'

     # Configuração da barra de status (após o carregamento dos módulos do Catppuccin)
     set -g status-left " "
     ...
     set -g status-right " #{E:@catppuccin_status_directory}"
     set -ag status-right "#{E:@catppuccin_status_session}"
     ```
   - Isso apagou o gatilho de salvamento do Continuum da barra de status. Como consequência, o auto-save **nunca mais salvou nada desde 03/11/2026 às 10:07**!
   - O arquivo de restauração em `~/.local/share/tmux/resurrect/last` ficou congelado no snapshot antigo (`tmux_resurrect_20261103T100755.txt`), que continha sessões antigas (`minha sessão`, `main`, `2`, `3`, `4`, `5`, etc.).
   - Toda vez que um terminal Alacritty abria ou o servidor iniciava, o continuum lia esse arquivo congelado de semanas atrás e ressuscitava tudo.

---

## User Review Required

> [!IMPORTANT]
> **Decisão sobre a Restauração Automática de Sessões (`tmux-continuum` e `tmux-resurrect`):**
> Você deseja:
> 1. **(Recomendado)** Manter a capacidade de salvar/restaurar, mas **limpar o histórico antigo agora** e corrigir a ordem no `.tmux.conf` para que o salvamento automático ocorra sobre o seu estado atual e você possa restaurar sob demanda (`Ctrl+a` + `Ctrl+r`) ou automaticamente apenas se desejar?
> 2. **Desativar a restauração automática no boot** (`set -g @continuum-restore 'off'`), deixando o resurrect apenas manual quando você quiser salvar (`Ctrl+a` + `Ctrl+s`) e restaurar (`Ctrl+a` + `Ctrl+r`), sem reabrir coisas velhas sozinho?
> 3. **Remover completamente** os plugins `tmux-resurrect` e `tmux-continuum` se você prefere sempre começar com um terminal limpo do zero.

---

## Open Questions

- Na navegação entre painéis do Tmux: você prefere navegar usando `Ctrl+a` seguido das setas (`←`, `↓`, `↑`, `→`), ou gostaria de habilitar também `Ctrl+a` seguido de `h`, `j`, `k`, `l` (com prefixo, estilo Vim)? *(Atualmente `H, J, K, L` maiúsculos são para redimensionar).*

---

## Proposed Changes

### Módulo Tmux

#### [MODIFY] [`tmux/.tmux.conf`](file:///home/gvao/.dotfiles/tmux/.tmux.conf)

1. **Garantir desvinculação completa de `Ctrl+hjkl` no nível de raiz (`-n` / root table):**
   ```tmux
   # Garantir que o Tmux não capture Ctrl+hjkl sem prefixo (libera Ctrl+l para limpar terminal)
   unbind -n C-h
   unbind -n C-j
   unbind -n C-k
   unbind -n C-l
   ```
2. **Reposicionar `run '~/.tmux/plugins/tpm/tpm'` para o final absoluto do arquivo**, conforme especificação oficial do TPM, para que plugins como `tmux-continuum` consigam anexar seus hooks após as configurações visuais de status-bar.
3. **Ajustar opções do continuum/resurrect** de acordo com a preferência escolhida (ex: desativar auto-restore automático ou corrigir o ciclo de snapshot).

### Limpeza de Estado em Execução e Snapshots Antigos

#### [CLEANUP] Sessões em background e arquivos de snapshot
1. Excluir o snapshot corrompido/antigo congelado:
   - `rm -rf ~/.local/share/tmux/resurrect/*`
2. Encerrar todas as instâncias e o servidor do tmux que guardam as sessões zumbis na memória:
   - `tmux kill-server`
3. Atualizar symlink ou recarregar para validar terminal limpo.

### Documentação (Regra de Repositório `GEMINI.md`)

#### [MODIFY] [`docs/TMUX_CHEATSHEET.md`](file:///home/gvao/.dotfiles/docs/TMUX_CHEATSHEET.md)
- Atualizar a seção de navegação e atalhos documentando explicitamente a liberação de `Ctrl+l` para `clear` nativo do terminal.
- Atualizar a seção de plugins explicando o comportamento de persistência do Resurrect/Continuum.

#### [MODIFY] [`README.md`](file:///home/gvao/.dotfiles/README.md)
- Atualizar a descrição do módulo tmux removendo qualquer menção legada ao `vim-tmux-navigator`.

---

## Verification Plan

### Automated Tests
1. Verificar bindings ativos no servidor tmux:
   ```bash
   tmux start-server
   tmux list-keys -T root | grep -E "C-h|C-j|C-k|C-l"
   # Esperado: nenhuma saída (tabela root limpa para essas teclas)
   ```
2. Verificar estado de sessões abertas:
   ```bash
   tmux list-sessions
   # Esperado: apenas as sessões novas ativas criadas intencionalmente
   ```
3. Verificar integridade dos symlinks do stow:
   ```bash
   ls -la ~/.tmux.conf
   ```

### Manual Verification
1. Abrir um novo terminal Alacritty.
2. Digitar comandos no shell e pressionar `Ctrl+l` — verificar que a tela é limpa instantaneamente (`clear screen`) e o foco não pula de painel.
3. Pressionar `Ctrl+a` seguido de `s` — verificar que a lista de sessões não contém mais as sessões antigas zumbis.
