"use strict";
const API_BASE_URL = 'http://localhost:8080';
const searchInput = document.getElementById('search-cpf-input');
const searchButton = document.getElementById('search-btn');
const resultDisplay = document.getElementById('result-display');
const userForm = document.getElementById('user-form');
const submitButton = document.getElementById('submit-btn');
const clearButton = document.getElementById('clear-btn');
const nomeInput = document.getElementById('nome');
const cpfCnpjInput = document.getElementById('cpf_cnpj');
const emailInput = document.getElementById('email');
const userDetailsContainer = document.getElementById('user-details-container');
const agenciaInput = document.getElementById('agencia');
const contaInput = document.getElementById('conta');
const bancoInput = document.getElementById('banco');
const pixInput = document.getElementById('pix');
const allUsersModal = document.getElementById('all-user-results-modal');
const editUserModal = document.getElementById('edit-user-modal');
const searchResultsModal = document.getElementById('search-results-modal');
const searchResultContent = document.getElementById('search-result-content');
const allUsersTableBody = document.getElementById('all-users-table-body');
const editNomeInput = document.getElementById('edit-nome');
const editCpfCnpjInput = document.getElementById('edit-cpf-cnpj');
const editEmailInput = document.getElementById('edit-email');
const editAgenciaInput = document.getElementById('edit-agencia');
const editContaInput = document.getElementById('edit-conta');
const editBancoInput = document.getElementById('edit-banco');
const editPixInput = document.getElementById('edit-pix');
const editUserForm = document.getElementById('edit-user-form');
const cancelEditBtn = document.getElementById('cancel-edit-btn');
const validationErrors = document.getElementById('validation-errors');
const errorList = document.getElementById('error-list');
const editValidationErrors = document.getElementById('edit-validation-errors');
const editErrorList = document.getElementById('edit-error-list');
// Pagination elements
const paginationControls = document.getElementById('pagination-controls');
// Pagination state
let currentPage = 1;
const usersPerPage = 10;
let totalUsers = 0;
let allUsers = [];
let banksData = [];
const loadBanks = async () => {
    try {
        const response = await fetch(`${API_BASE_URL}/banks`);
        if (!response.ok)
            throw new Error('Erro ao carregar bancos');
        banksData = await response.json();
    }
    catch (error) {
        console.error('Error loading banks:', error);
    }
};
const loadBanksIntoSelect = async () => {
    await loadBanks();
    const bancoSelect = document.getElementById('banco');
    const editBancoSelect = document.getElementById('edit-banco');
    if (bancoSelect && editBancoSelect) {
        [bancoSelect, editBancoSelect].forEach(select => {
            select.innerHTML = '<option value="">Selecione um banco</option>';
            banksData.forEach(bank => {
                const option = document.createElement('option');
                option.value = bank.code;
                option.textContent = `${bank.code} - ${bank.name}`;
                select.appendChild(option);
            });
        });
    }
};
const getBankNameByCode = (code) => {
    const bank = banksData.find(b => b.code === code);
    return bank ? bank.name : code;
};
const formatCPF = (value) => {
    const cleaned = value.replace(/\D/g, '');
    if (cleaned.length <= 3) {
        return cleaned;
    }
    else if (cleaned.length <= 6) {
        return cleaned.replace(/(\d{3})(\d+)/, '$1.$2');
    }
    else if (cleaned.length <= 9) {
        return cleaned.replace(/(\d{3})(\d{3})(\d+)/, '$1.$2.$3');
    }
    else if (cleaned.length <= 11) {
        return cleaned.replace(/(\d{3})(\d{3})(\d{3})(\d+)/, '$1.$2.$3-$4');
    }
    else {
        return cleaned.substring(0, 14).replace(/(\d{2})(\d{3})(\d{3})(\d{4})(\d+)/, '$1.$2.$3/$4-$5');
    }
};
const applyCPFFormatting = (input) => {
    input.addEventListener('input', (e) => {
        const target = e.target;
        const cursorPosition = target.selectionStart;
        const oldValue = target.value;
        const newValue = formatCPF(target.value);
        target.value = newValue;
        const diff = newValue.length - oldValue.length;
        if (cursorPosition !== null) {
            target.setSelectionRange(cursorPosition + diff, cursorPosition + diff);
        }
    });
};
const clearValidationErrors = () => {
    if (validationErrors)
        validationErrors.style.display = 'none';
    if (errorList)
        errorList.innerHTML = '';
    if (editValidationErrors)
        editValidationErrors.style.display = 'none';
    if (editErrorList)
        editErrorList.innerHTML = '';
};
const displayValidationErrors = (errors, isEdit = false) => {
    const errorContainer = isEdit ? editValidationErrors : validationErrors;
    const errorUl = isEdit ? editErrorList : errorList;
    if (errorContainer && errorUl) {
        errorUl.innerHTML = '';
        errors.forEach(error => {
            const li = document.createElement('li');
            li.textContent = error;
            errorUl.appendChild(li);
        });
        errorContainer.style.display = 'block';
    }
};
const validateForm = (isEdit = false) => {
    const errors = [];
    const nome = isEdit ? editNomeInput === null || editNomeInput === void 0 ? void 0 : editNomeInput.value : nomeInput === null || nomeInput === void 0 ? void 0 : nomeInput.value;
    const cpfCnpj = isEdit ? editCpfCnpjInput === null || editCpfCnpjInput === void 0 ? void 0 : editCpfCnpjInput.value : cpfCnpjInput === null || cpfCnpjInput === void 0 ? void 0 : cpfCnpjInput.value;
    const email = isEdit ? editEmailInput === null || editEmailInput === void 0 ? void 0 : editEmailInput.value : emailInput === null || emailInput === void 0 ? void 0 : emailInput.value;
    const agencia = isEdit ? editAgenciaInput === null || editAgenciaInput === void 0 ? void 0 : editAgenciaInput.value : agenciaInput === null || agenciaInput === void 0 ? void 0 : agenciaInput.value;
    const conta = isEdit ? editContaInput === null || editContaInput === void 0 ? void 0 : editContaInput.value : contaInput === null || contaInput === void 0 ? void 0 : contaInput.value;
    const banco = isEdit ? editBancoInput === null || editBancoInput === void 0 ? void 0 : editBancoInput.value : bancoInput === null || bancoInput === void 0 ? void 0 : bancoInput.value;
    const pix = isEdit ? editPixInput === null || editPixInput === void 0 ? void 0 : editPixInput.value : pixInput === null || pixInput === void 0 ? void 0 : pixInput.value;
    if (!nome || nome.trim().length < 2) {
        errors.push('Nome é obrigatório e deve ter pelo menos 2 caracteres');
    }
    if (!cpfCnpj || !/^\d{11}$|^\d{14}$/.test(cpfCnpj.replace(/\D/g, ''))) {
        errors.push('CPF/CNPJ deve estar no formato 000.000.000-00 ou 00.000.000/0000-00');
    }
    if (!email || !/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(email)) {
        errors.push('E-mail deve ter um formato válido');
    }
    if (!agencia || !/^\d{4}$/.test(agencia)) {
        errors.push('Agência deve ter exatamente 4 dígitos');
    }
    if (!conta || !/^\d{11}$/.test(conta)) {
        errors.push('Conta deve ter exatamente 11 dígitos');
    }
    if (!banco || !/^\d{3}$/.test(banco)) {
        errors.push('Código do banco deve ter exatamente 3 dígitos');
    }
    else if (!banksData.some(b => b.code === banco)) {
        errors.push('Código de banco inválido');
    }
    if (!pix || pix.trim().length === 0) {
        errors.push('Chave PIX é obrigatória');
    }
    return errors;
};
const findUserByCpf = async () => {
    const cpf = searchInput.value.trim();
    if (!cpf) {
        resultDisplay.textContent = 'Por favor, digite um CPF.';
        return;
    }
    searchButton.disabled = true;
    searchButton.innerHTML = 'Buscando...';
    try {
        const response = await fetch(`${API_BASE_URL}/users/${cpf}`);
        if (!response.ok) {
            const errorResult = await response.json();
            throw new Error(errorResult.Error || errorResult.error || 'Usuário não encontrado.');
        }
        const user = await response.json();
        displayUserDetailsInModal(user);
        openSearchResultsModal();
        resultDisplay.textContent = 'Usuário encontrado!';
    }
    catch (error) {
        resultDisplay.textContent = `Falha na busca: ${error}`;
        searchResultContent.innerHTML = `<p style="color: red;">Erro: ${error}</p>`;
        openSearchResultsModal();
    }
    finally {
        searchButton.disabled = false;
        searchButton.innerHTML = `
            <img src="../public/search.svg" alt="Buscar" style="width: 16px; height: 16px; margin-right: 5px;">
            Buscar
        `;
    }
};
const displayUserDetailsInModal = (user) => {
    if (searchResultContent) {
        searchResultContent.innerHTML = `
            <div class="user-details">
                <div class="user-info">
                    <h3>Informações do Usuário</h3>
                    <p><strong>ID:</strong> ${user.id}</p>
                    <p><strong>Nome:</strong> ${user.name}</p>
                    <p><strong>CPF/CNPJ:</strong> ${user.cpf_cnpj}</p>
                    <p><strong>E-mail:</strong> ${user.email}</p>
                    <p><strong>Agência:</strong> ${user.conta_bancaria.agencia}</p>
                    <p><strong>Conta:</strong> ${user.conta_bancaria.conta}</p>
                    <p><strong>Banco:</strong> ${user.conta_bancaria.banco} - ${getBankNameByCode(user.conta_bancaria.banco)}</p>
                    <p><strong>PIX:</strong> ${user.conta_bancaria.pix}</p>
                    <p><strong>Criado em:</strong> ${new Date(user.created_at).toLocaleString()}</p>
                    <div class="user-actions">
                        <button class="btn-edit" onclick="openEditModal('${user.cpf_cnpj}')">
                            <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                                <path d="M11 4H4a2 2 0 0 0-2 2v14a2 2 0 0 0 2 2h14a2 2 0 0 0 2-2v-7"></path>
                                <path d="M18.5 2.5a2.121 2.121 0 0 1 3 3L12 15l-4 1 1-4 9.5-9.5z"></path>
                            </svg>
                            Editar
                        </button>
                        <button class="btn-delete" onclick="confirmDeleteUser('${user.cpf_cnpj}')">
                            <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                                <polyline points="3,6 5,6 21,6"></polyline>
                                <path d="M19,6v14a2,2 0 0,1-2,2H7a2,2 0 0,1-2-2V6m3,0V4a2,2 0 0,1,2-2h4a2,2 0 0,1,2,2v2"></path>
                                <line x1="10" y1="11" x2="10" y2="17"></line>
                                <line x1="14" y1="11" x2="14" y2="17"></line>
                            </svg>
                            Deletar
                        </button>
                    </div>
                </div>
            </div>
        `;
    }
};
const openSearchResultsModal = () => {
    if (searchResultsModal) {
        searchResultsModal.style.display = 'block';
    }
};
const closeSearchResultsModal = () => {
    if (searchResultsModal) {
        searchResultsModal.style.display = 'none';
    }
};
const displayUserDetails = (user) => {
    if (userDetailsContainer) {
        userDetailsContainer.innerHTML = `
            <div class="user-details">
                <div class="user-info">
                    <h3>Informações do Usuário</h3>
                    <p><strong>ID:</strong> ${user.id}</p>
                    <p><strong>Nome:</strong> ${user.name}</p>
                    <p><strong>CPF/CNPJ:</strong> ${user.cpf_cnpj}</p>
                    <p><strong>E-mail:</strong> ${user.email}</p>
                    <p><strong>Agência:</strong> ${user.conta_bancaria.agencia}</p>
                    <p><strong>Conta:</strong> ${user.conta_bancaria.conta}</p>
                    <p><strong>Banco:</strong> ${user.conta_bancaria.banco} - ${getBankNameByCode(user.conta_bancaria.banco)}</p>
                    <p><strong>PIX:</strong> ${user.conta_bancaria.pix}</p>
                    <p><strong>Criado em:</strong> ${new Date(user.created_at).toLocaleString()}</p>
                    <div class="user-actions">
                        <button class="btn-edit" onclick="openEditModal('${user.cpf_cnpj}')">
                            <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                                <path d="M11 4H4a2 2 0 0 0-2 2v14a2 2 0 0 0 2 2h14a2 2 0 0 0 2-2v-7"></path>
                                <path d="M18.5 2.5a2.121 2.121 0 0 1 3 3L12 15l-4 1 1-4 9.5-9.5z"></path>
                            </svg>
                            Editar
                        </button>
                        <button class="btn-delete" onclick="confirmDeleteUser('${user.cpf_cnpj}')">
                            <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                                <polyline points="3,6 5,6 21,6"></polyline>
                                <path d="M19,6v14a2,2 0 0,1-2,2H7a2,2 0 0,1-2-2V6m3,0V4a2,2 0 0,1,2-2h4a2,2 0 0,1,2,2v2"></path>
                                <line x1="10" y1="11" x2="10" y2="17"></line>
                                <line x1="14" y1="11" x2="14" y2="17"></line>
                            </svg>
                            Deletar
                        </button>
                    </div>
                </div>
            </div>
        `;
    }
};
const confirmDeleteUser = async (cpf) => {
    if (!confirm(`Tem certeza que deseja deletar o usuário com CPF ${cpf}?`))
        return;
    try {
        const response = await fetch(`${API_BASE_URL}/users/${cpf}`, { method: 'DELETE' });
        const result = await response.json();
        if (!response.ok) {
            throw new Error(result.Error || result.error || 'Erro ao deletar usuário');
        }
        resultDisplay.textContent = result.Message || result.message || 'Usuário deletado com sucesso!';
        refreshDisplayedUser();
        refreshUsersModal();
    }
    catch (error) {
        resultDisplay.textContent = `Falha ao deletar: ${error}`;
    }
};
const refreshDisplayedUser = () => {
    if (userDetailsContainer && userDetailsContainer.innerHTML.trim() !== '') {
        const cpf = searchInput.value;
        if (cpf) {
            findUserByCpf();
        }
    }
};
const refreshUsersModal = () => {
    if (allUsersModal && allUsersModal.style.display === 'block') {
        fetchAllUsers();
    }
};
const fetchAllUsers = async (page = 1) => {
    if (!allUsersTableBody)
        return;
    currentPage = page;
    allUsersTableBody.innerHTML = '<tr><td colspan="9">Carregando...</td></tr>';
    try {
        const response = await fetch(`${API_BASE_URL}/users`);
        if (!response.ok)
            throw new Error('Erro ao carregar usuários.');
        const users = await response.json();
        allUsers = users;
        totalUsers = users.length;
        displayUsersPage();
        createPaginationControls();
    }
    catch (error) {
        allUsersTableBody.innerHTML = `<tr><td colspan="9">${error}</td></tr>`;
        if (paginationControls) {
            paginationControls.innerHTML = '';
        }
    }
};
const displayUsersPage = () => {
    if (!allUsersTableBody)
        return;
    const startIndex = (currentPage - 1) * usersPerPage;
    const endIndex = startIndex + usersPerPage;
    const pageUsers = allUsers.slice(startIndex, endIndex);
    allUsersTableBody.innerHTML = '';
    if (pageUsers && pageUsers.length > 0) {
        pageUsers.forEach(user => {
            const row = allUsersTableBody.insertRow();
            const bankFullName = `${user.conta_bancaria.banco} - ${getBankNameByCode(user.conta_bancaria.banco)}`;
            const bankDisplayName = bankFullName.length > 20 ? `${user.conta_bancaria.banco} - ${getBankNameByCode(user.conta_bancaria.banco).substring(0, 15)}...` : bankFullName;
            row.innerHTML = `
                <td>${user.id}</td>
                <td title="${user.name}">${user.name}</td>
                <td>${user.cpf_cnpj}</td>
                <td title="${user.email}">${user.email}</td>
                <td>${user.conta_bancaria.agencia}</td>
                <td>${user.conta_bancaria.conta}</td>
                <td title="${bankFullName}">${bankDisplayName}</td>
                <td title="${user.conta_bancaria.pix}">${user.conta_bancaria.pix}</td>
                <td>${new Date(user.created_at).toLocaleString()}</td>
            `;
        });
    }
    else {
        allUsersTableBody.innerHTML = '<tr><td colspan="9">Nenhum usuário encontrado.</td></tr>';
    }
};
const createPaginationControls = () => {
    if (!paginationControls)
        return;
    const totalPages = Math.ceil(totalUsers / usersPerPage);
    if (totalPages <= 1) {
        paginationControls.innerHTML = '';
        return;
    }
    let paginationHTML = '<div class="pagination">';
    // Previous button
    if (currentPage > 1) {
        paginationHTML += `<button class="pagination-btn" onclick="changePage(${currentPage - 1})">‹ Anterior</button>`;
    }
    // Page numbers
    const startPage = Math.max(1, currentPage - 2);
    const endPage = Math.min(totalPages, currentPage + 2);
    if (startPage > 1) {
        paginationHTML += `<button class="pagination-btn" onclick="changePage(1)">1</button>`;
        if (startPage > 2) {
            paginationHTML += '<span class="pagination-ellipsis">...</span>';
        }
    }
    for (let i = startPage; i <= endPage; i++) {
        const activeClass = i === currentPage ? ' active' : '';
        paginationHTML += `<button class="pagination-btn${activeClass}" onclick="changePage(${i})">${i}</button>`;
    }
    if (endPage < totalPages) {
        if (endPage < totalPages - 1) {
            paginationHTML += '<span class="pagination-ellipsis">...</span>';
        }
        paginationHTML += `<button class="pagination-btn" onclick="changePage(${totalPages})">${totalPages}</button>`;
    }
    // Next button
    if (currentPage < totalPages) {
        paginationHTML += `<button class="pagination-btn" onclick="changePage(${currentPage + 1})">Próxima ›</button>`;
    }
    paginationHTML += '</div>';
    // Add pagination info
    const startItem = (currentPage - 1) * usersPerPage + 1;
    const endItem = Math.min(currentPage * usersPerPage, totalUsers);
    paginationHTML += `<div class="pagination-info">Mostrando ${startItem}-${endItem} de ${totalUsers} usuários</div>`;
    paginationControls.innerHTML = paginationHTML;
};
const changePage = (page) => {
    currentPage = page;
    displayUsersPage();
    createPaginationControls();
};
const handleCreateUser = async () => {
    clearValidationErrors();
    const validationErrors = validateForm();
    if (validationErrors.length > 0) {
        displayValidationErrors(validationErrors);
        return;
    }
    const userData = {
        name: nomeInput.value,
        cpf_cnpj: cpfCnpjInput.value,
        email: emailInput.value,
        conta_bancaria: {
            agencia: agenciaInput.value,
            conta: contaInput.value,
            banco: bancoInput.value,
            pix: pixInput.value,
        },
    };
    resultDisplay.textContent = 'Criando usuário...';
    try {
        const response = await fetch(`${API_BASE_URL}/users`, {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify(userData),
        });
        const result = await response.json();
        if (!response.ok) {
            if (result.validation_errors) {
                displayValidationErrors(result.validation_errors);
                return;
            }
            throw new Error(result.Error || result.error || 'Erro ao criar usuário');
        }
        resultDisplay.textContent = result.Message || result.message || 'Usuário criado com sucesso!';
        clearForm();
        refreshUsersModal();
    }
    catch (error) {
        resultDisplay.textContent = `Falha ao criar usuário: ${error}`;
    }
};
const handleUpdateUser = async () => {
    clearValidationErrors();
    const validationErrors = validateForm(true);
    if (validationErrors.length > 0) {
        displayValidationErrors(validationErrors, true);
        return;
    }
    const cpf = editCpfCnpjInput.value;
    const updateData = {
        name: editNomeInput.value,
        email: editEmailInput.value,
        conta_bancaria: {
            agencia: editAgenciaInput.value,
            conta: editContaInput.value,
            banco: editBancoInput.value,
            pix: editPixInput.value,
        },
    };
    try {
        const response = await fetch(`${API_BASE_URL}/users/${cpf}`, {
            method: 'PUT',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify(updateData),
        });
        const result = await response.json();
        if (!response.ok) {
            if (result.validation_errors) {
                displayValidationErrors(result.validation_errors, true);
                return;
            }
            throw new Error(result.Error || result.error || 'Erro ao atualizar usuário');
        }
        resultDisplay.textContent = result.Message || result.message || 'Usuário atualizado com sucesso!';
        closeEditModal();
        refreshDisplayedUser();
        refreshUsersModal();
    }
    catch (error) {
        resultDisplay.textContent = `Falha ao atualizar usuário: ${error}`;
    }
};
const clearForm = () => {
    userForm.reset();
    clearValidationErrors();
    resultDisplay.textContent = 'Aguardando ação...';
};
const openAllUsersModal = () => {
    if (allUsersModal) {
        currentPage = 1; // Reset to first page when opening modal
        allUsersModal.style.display = 'block';
        fetchAllUsers();
    }
};
const closeAllUsersModal = () => {
    if (allUsersModal) {
        allUsersModal.style.display = 'none';
    }
};
const openEditModal = (cpf) => {
    if (!editUserModal)
        return;
    closeSearchResultsModal();
    const cpfToSearch = cpf || searchInput.value;
    if (!cpfToSearch)
        return;
    fetch(`${API_BASE_URL}/users/${cpfToSearch}`)
        .then(response => response.json())
        .then((user) => {
        editCpfCnpjInput.value = user.cpf_cnpj;
        editNomeInput.value = user.name;
        editEmailInput.value = user.email;
        editAgenciaInput.value = user.conta_bancaria.agencia;
        editContaInput.value = user.conta_bancaria.conta;
        editBancoInput.value = user.conta_bancaria.banco;
        editPixInput.value = user.conta_bancaria.pix;
        editUserModal.style.display = 'block';
    })
        .catch(error => {
        console.error('Error loading user for edit:', error);
    });
};
const closeEditModal = () => {
    if (editUserModal) {
        editUserModal.style.display = 'none';
        clearValidationErrors();
    }
};
searchButton.addEventListener('click', findUserByCpf);
userForm.addEventListener('submit', (e) => {
    e.preventDefault();
    handleCreateUser();
});
if (clearButton)
    clearButton.addEventListener('click', clearForm);
document.addEventListener('DOMContentLoaded', () => {
    loadBanksIntoSelect();
    if (cpfCnpjInput)
        applyCPFFormatting(cpfCnpjInput);
    if (editCpfCnpjInput)
        applyCPFFormatting(editCpfCnpjInput);
    const closeButtons = document.querySelectorAll('.close');
    closeButtons.forEach(button => {
        button.addEventListener('click', () => {
            closeAllUsersModal();
            closeEditModal();
            closeSearchResultsModal();
        });
    });
    window.addEventListener('click', (event) => {
        if (event.target === allUsersModal) {
            closeAllUsersModal();
        }
        if (event.target === editUserModal) {
            closeEditModal();
        }
        if (event.target === searchResultsModal) {
            closeSearchResultsModal();
        }
    });
    if (editUserForm) {
        editUserForm.addEventListener('submit', (e) => {
            e.preventDefault();
            handleUpdateUser();
        });
    }
    if (cancelEditBtn) {
        cancelEditBtn.addEventListener('click', closeEditModal);
    }
    const verTodosBtn = document.getElementById('view-all-users-btn');
    if (verTodosBtn) {
        verTodosBtn.addEventListener('click', openAllUsersModal);
    }
});
window.openEditModal = openEditModal;
window.confirmDeleteUser = confirmDeleteUser;
window.changePage = changePage;
//# sourceMappingURL=index.js.map