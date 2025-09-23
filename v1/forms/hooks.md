# Hooks
Your forms & fields have different hooks which allow you greater control over how they hydrates/de-hydrate, how they validates, and what action it performs on submit (after all validation).


## Form Hooks
### Hydration
* MutateFormDataBeforeFill
* AfterFill


### Validation
* MutateFormDataBeforeValidation
* PrepareForValidation
* AfterValidation

### Action
* MutateFormDataBeforeSave
* BeforeSave
* AfterSave

## Field Hooks
* MutateStateForValidation
* BeforeStateDehydrated
* AfterStateDehydrated