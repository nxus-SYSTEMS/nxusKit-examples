//! Load CLIPS rules, assert animal facts, and print their classifications.
//!
//! Run with: cargo run --bin animal_classification

use std::path::Path;

use nxuskit::{ClipsSession, NxuskitError};

fn classify(session: &ClipsSession, title: &str, animals: &[&str]) -> Result<(), NxuskitError> {
    println!("--- {title} ---");
    session.reset()?;
    for animal in animals {
        // Native CLIPS syntax keeps symbols such as warm and yes unquoted.
        session.fact_assert_string(animal)?;
    }

    session.run(None)?;
    for fact in session.facts_by_template("classification")? {
        let name = session.fact_get_slot(fact, "animal-name")?;
        let category = session.fact_get_slot(fact, "category")?;
        let confidence = session.fact_get_slot(fact, "confidence")?;
        let reason = session.fact_get_slot(fact, "reason")?;
        println!(
            "{}: {} ({}) - {}",
            name.as_string()?,
            category.as_symbol()?,
            confidence.as_symbol()?,
            reason.as_string()?
        );
    }
    println!();
    Ok(())
}

fn main() -> Result<(), Box<dyn std::error::Error>> {
    let rules = Path::new(env!("CARGO_MANIFEST_DIR"))
        .join("../../../shared/rules/animal-classification.clp");
    let session = ClipsSession::create()?;
    session.load_file(rules.to_str().ok_or("CLIPS rule path must be UTF-8")?)?;

    println!("=== Animal Classification Expert System ===\n");

    classify(
        &session,
        "Dog",
        &[
            r#"(animal (name "Buddy") (has-backbone yes) (body-temperature warm)
                     (has-feathers no) (has-fur yes) (has-scales no)
                     (lives-in-water no) (can-fly no) (lays-eggs no))"#,
        ],
    )?;
    classify(
        &session,
        "Eagle",
        &[
            r#"(animal (name "Skyler") (has-backbone yes) (body-temperature warm)
                     (has-feathers yes) (has-fur no) (has-scales no)
                     (lives-in-water no) (can-fly yes) (lays-eggs yes))"#,
        ],
    )?;
    classify(
        &session,
        "Salmon",
        &[
            r#"(animal (name "Finn") (has-backbone yes) (body-temperature cold)
                     (has-feathers no) (has-fur no) (has-scales yes)
                     (lives-in-water yes) (can-fly no) (lays-eggs yes))"#,
        ],
    )?;
    classify(
        &session,
        "Platypus",
        &[
            r#"(animal (name "Perry") (has-backbone yes) (body-temperature warm)
                     (has-feathers no) (has-fur yes) (has-scales no)
                     (lives-in-water partial) (can-fly no) (lays-eggs yes))"#,
        ],
    )?;
    classify(
        &session,
        "Multiple animals",
        &[
            r#"(animal (name "Frog") (has-backbone yes) (body-temperature cold)
                       (has-feathers no) (has-fur no) (has-scales no)
                       (lives-in-water partial) (can-fly no) (lays-eggs yes))"#,
            r#"(animal (name "Penguin") (has-backbone yes) (body-temperature warm)
                       (has-feathers yes) (has-fur no) (has-scales no)
                       (lives-in-water partial) (can-fly no) (lays-eggs yes))"#,
            r#"(animal (name "Spider") (has-backbone no) (body-temperature cold)
                       (has-feathers no) (has-fur no) (has-scales no)
                       (lives-in-water no) (can-fly no) (lays-eggs yes))"#,
        ],
    )?;

    println!("=== Animal Classification Complete ===");
    Ok(())
}
