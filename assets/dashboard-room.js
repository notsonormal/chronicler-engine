const NEW_ROOM_VALUE = "__new__";
const EMPTY_ROOM_DESCRIPTION = "No description.";

function roomFormOf(element) {
  const form = element.closest("form[data-room-form]");
  return form && form.closest("#edit-dialog") ? form : null;
}

function syncRoomForm(form, focusName) {
  const select = form.elements.room_id;
  const description = form.querySelector("#room-select-description");
  const newFields = form.querySelector("#room-new-fields");
  const nameInput = form.elements.name;
  if (!select || !newFields) return;
  const creating = select.value === NEW_ROOM_VALUE;
  newFields.hidden = !creating;
  if (nameInput) nameInput.required = creating;
  if (description) {
    description.hidden = creating;
    if (!creating) {
      const option = select.selectedOptions[0];
      const text = option ? (option.dataset.description || "").trim() : "";
      description.textContent = text || EMPTY_ROOM_DESCRIPTION;
    }
  }
  if (creating && focusName && nameInput) nameInput.focus();
}

document.addEventListener("change", function (evt) {
  const target = evt.target;
  if (!(target instanceof HTMLSelectElement) || target.name !== "room_id") return;
  const form = roomFormOf(target);
  if (!form) return;
  syncRoomForm(form, true);
});
