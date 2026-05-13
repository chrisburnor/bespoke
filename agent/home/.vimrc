set winaltkeys=no
set nocompatible


let mapleader=","

" Use True Colors
set termguicolors

" Filetypes
filetype plugin on
filetype indent on

" Splits
set splitbelow
set splitright

" Buffers
" Hide abandoned (edited) buffers instead of unloading them
set hidden

" Tabs and Indentation
set tabstop=2
set backspace=indent,eol,start
set tabpagemax=50
set showtabline=2
set expandtab

" Indentation
set autoindent
set copyindent
set shiftwidth=2
set shiftround
set modelines=0

" Navigation
set number
set cursorline

" Search tweaks
set smarttab
set incsearch
set hlsearch
set showmatch
set ignorecase
set smartcase

" History
set history=1000
set undolevels=1000
set undofile
set wildignore=*.swp,*.bak,*.pyc,*.class,*so,*.zip
set wildignore+=static/**,media/**,tmp/**

" Wild mode for command completion
set wildmenu 
set wildmode=list:longest,full 
set lazyredraw

" Folds
" Use syntax folding
set foldmethod=syntax
" Don't close folds when opening file
set nofoldenable
set foldlevelstart=99999


" Better wrapped lines handling
nmap j gj
nmap k gk

" Tabs

" Switch tabs just like in vimium and move tabs left and right according to standard vim keybindings

" Tab Nav
noremap <silent> J :tabprevious<cr>
noremap <silent> K :tabnext<cr>
nmap <silent> H :execute 'silent! tabmove ' . (tabpagenr()-2)<CR>
nmap <silent> L :execute 'silent! tabmove ' . tabpagenr()<CR>

" Splits

" Better split keys
nmap __ :sp<cr>
nmap <Bar><Bar> :vsp<cr>

" Split Navigation
nnoremap <C-J> <C-W><C-J>
nnoremap <C-K> <C-W><C-K>
nnoremap <C-L> <C-W><C-L>
nnoremap <C-H> <C-W><C-H>

" Buffer Navigation
nnoremap <C-<> :bp<cr>
nnoremap <C->> :bn<cr>

" Clear Search on Esc
map <silent> <esc> :noh <CR>

" Tab Completion
imap <tab> <C-n>

" Hack to fix redo
nmap <C-R> :redo<cr>

" Close buffer
nmap <silent> <leader>c :bd<cr>
" Close pane
nmap <silent> <C-c> :q<cr>

" Last
map ; :
